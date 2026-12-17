package proxy

import (
	"context"
	"io"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/robinbraemer/event"
	"github.com/stretchr/testify/require"
	"go.minekube.com/gate/pkg/edition/java/config"
	"go.minekube.com/gate/pkg/edition/java/netmc"
	cfgpacket "go.minekube.com/gate/pkg/edition/java/proto/packet/config"
	"go.minekube.com/gate/pkg/edition/java/proto/state"
	"go.minekube.com/gate/pkg/edition/java/proto/version"
	"go.minekube.com/gate/pkg/edition/java/proxy/internal/resourcepack"
	"go.minekube.com/gate/pkg/gate/proto"
	"go.minekube.com/gate/pkg/util/configutil"
	"go.minekube.com/gate/pkg/util/uuid"
)

func TestConfigSwitchDeadline(t *testing.T) {
	for _, outcome := range []string{"silent", "acknowledged", "canceled", "superseded"} {
		t.Run(outcome, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				configHandler, player, server, _ := newTestConfigHandler(t)
				gate := player.proxy
				gate.cfg = &config.Config{
					ConnectionTimeout: configutil.Duration(5 * time.Second),
					ReadTimeout:       configutil.Duration(time.Minute),
				}
				gate.playerIDs = make(map[uuid.UUID]*connectedPlayer)
				gate.playerNames = make(map[string]*connectedPlayer)
				player.configProvider, player.registrar, player.eventMgr = gate, gate, event.Nop
				player.profile = newRegistryTestPlayer(uuid.New(), "TestPlayer").profile
				player.bundleHandler = &resourcepack.BundleDelimiterHandler{Player: player}
				player.chatQueue = newChatQueue(player)
				player.setInFlightConnection(server)
				client, peer := net.Pipe()
				defer peer.Close()
				go io.Copy(io.Discard, peer)
				player.MinecraftConn, _ = netmc.NewMinecraftConn(context.Background(), client, proto.ServerBound, time.Minute, 5*time.Second, -1, nil)
				defer player.Close()
				player.SetProtocol(version.Minecraft_1_21.Protocol)
				play := &clientPlaySessionHandler{player: player}
				player.SetActiveSessionHandler(state.Play, play)
				player.AddSessionHandler(state.Config, configHandler)
				require.True(t, gate.registerConnection(player))

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				results := make(chan *connResponse, 1)
				login := &backendLoginSessionHandler{
					serverConn:         server,
					sessionHandlerDeps: player.sessionHandlerDeps,
					requestCtx:         &connRequestCxt{Context: ctx, response: results},
				}
				done := make(chan struct{})
				start := time.Now()
				go func() {
					defer close(done)
					login.handleServerLoginSuccess()
				}()
				synctest.Wait()
				require.True(t, player.pendingConfigurationSwitch.Load())
				require.False(t, gate.canRegisterConnection(player))

				switch outcome {
				case "acknowledged":
					// A slow, healthy client can take longer than the dial budget.
					time.Sleep(12 * time.Second)
					play.handleFinishedUpdate(&cfgpacket.FinishedUpdate{})
				case "canceled":
					cancel()
				case "superseded":
					player.setInFlightConnection(newServerConnection(server.server, nil, player))
				}
				<-done
				switch outcome {
				case "acknowledged":
					cancel()
					time.Sleep(2 * time.Minute)
					require.Empty(t, results)
					require.Same(t, server, configHandler.mu.readyServer)
					require.Same(t, player, gate.Player(player.ID()))
				case "superseded":
					require.ErrorIs(t, (<-results).error, context.DeadlineExceeded)
					require.True(t, player.Active())
					require.Same(t, player, gate.Player(player.ID()))
				default:
					if outcome == "silent" {
						require.Equal(t, time.Minute, time.Since(start))
						require.ErrorIs(t, (<-results).error, context.DeadlineExceeded)
					} else {
						require.ErrorIs(t, (<-results).error, context.Canceled)
					}
					require.False(t, player.Active())
					require.Nil(t, server.conn())
					require.True(t, gate.canRegisterConnection(newRegistryTestPlayer(player.ID(), player.Username())))
				}
			})
		})
	}
}
