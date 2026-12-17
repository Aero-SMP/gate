package netmc

import (
	"context"
	"io"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.minekube.com/common/minecraft/component"
	"go.minekube.com/gate/pkg/edition/java/proto/packet"
	"go.minekube.com/gate/pkg/edition/java/proto/state"
	"go.minekube.com/gate/pkg/edition/java/proto/version"
	"go.minekube.com/gate/pkg/gate/proto"
)

func TestCloseWithStalledWriter(t *testing.T) {
	// Use a real clock here. The second sender blocks on the encoder
	// mutex, which prevents a synctest clock from advancing.
	base, peer := net.Pipe()
	defer peer.Close()
	conn, _ := NewMinecraftConn(context.Background(), base, proto.ServerBound, time.Minute, time.Minute, -1, nil)
	conn.SetProtocol(version.Minecraft_1_21.Protocol)
	conn.SetState(state.Play)
	writeDone := make(chan error, 1)
	go func() { writeDone <- conn.Write([]byte{1, 2, 3}) }()
	// Read just the length byte so the first writer still owns the encoder.
	require.NoError(t, peer.SetReadDeadline(time.Now().Add(2*time.Second)))
	_, err := peer.Read(make([]byte, 1))
	require.NoError(t, err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = CloseWith(conn, packet.NewDisconnect(&component.Text{Content: "bye"}, conn.Protocol(), conn.State().State))
	}()
	select {
	case <-done:
		require.True(t, Closed(conn))
		require.Error(t, <-writeDone)
	case <-time.After(3 * time.Second):
		t.Fatal("disconnect blocked behind an outstanding write")
	}
}

func TestLargeBufferedWriteDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		base, peer := net.Pipe()
		defer peer.Close()
		conn, _ := NewMinecraftConn(context.Background(), base, proto.ServerBound, time.Minute, 5*time.Second, -1, nil)
		// An oversized frame writes directly to the network before Flush.
		start := time.Now()
		err := conn.BufferPayload(make([]byte, 8192))
		var timeout net.Error
		require.ErrorAs(t, err, &timeout)
		require.True(t, timeout.Timeout())
		require.Equal(t, 5*time.Second, time.Since(start))
		require.True(t, Closed(conn))
	})
}

func TestCloseWithDeliversDisconnectToHealthyClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		base, peer := net.Pipe()
		defer peer.Close()
		conn, _ := NewMinecraftConn(context.Background(), base, proto.ServerBound, time.Minute, 5*time.Second, -1, nil)
		conn.SetProtocol(version.Minecraft_1_21.Protocol)
		conn.SetState(state.Login)
		done := make(chan error, 1)
		go func() {
			done <- CloseWith(conn, packet.NewDisconnect(&component.Text{Content: "bye"}, conn.Protocol(), conn.State().State))
		}()
		data, err := io.ReadAll(peer)
		require.NoError(t, err)
		require.Contains(t, string(data), "bye")
		require.NoError(t, <-done)
	})
}
