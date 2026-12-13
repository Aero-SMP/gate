package proxy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.minekube.com/gate/pkg/edition/java/profile"
	"go.minekube.com/gate/pkg/util/uuid"
)

func newRegistryTestPlayer(id uuid.UUID, name string) *connectedPlayer {
	return &connectedPlayer{profile: &profile.GameProfile{ID: id, Name: name}}
}

// A reconnect can register a replacement before the old connection's teardown
// runs. The stale teardown must not unregister the replacement.
func TestUnregisterConnectionKeepsReplacement(t *testing.T) {
	id := uuid.New()
	old := newRegistryTestPlayer(id, "Steve")
	replacement := newRegistryTestPlayer(id, "Steve")
	p := &Proxy{
		playerIDs:   map[uuid.UUID]*connectedPlayer{id: replacement},
		playerNames: map[string]*connectedPlayer{"steve": replacement},
	}

	require.False(t, p.unregisterConnection(old))
	require.Same(t, replacement, p.Player(id))
	require.Same(t, replacement, p.PlayerByName("Steve"))
	require.Equal(t, 1, p.PlayerCount())
}

func TestUnregisterConnectionRemovesCurrentPlayer(t *testing.T) {
	id := uuid.New()
	player := newRegistryTestPlayer(id, "Steve")
	p := &Proxy{
		playerIDs:   map[uuid.UUID]*connectedPlayer{id: player},
		playerNames: map[string]*connectedPlayer{"steve": player},
	}

	require.True(t, p.unregisterConnection(player))
	require.Nil(t, p.Player(id))
	require.Nil(t, p.PlayerByName("Steve"))
	require.Equal(t, 0, p.PlayerCount())
}

// A server switch registers the player on the new backend before the old
// backend session tears down. The stale teardown must keep the new entry.
func TestServerPlayersRemoveKeepsReplacement(t *testing.T) {
	id := uuid.New()
	old := newRegistryTestPlayer(id, "Steve")
	replacement := newRegistryTestPlayer(id, "Steve")
	list := newPlayers()
	list.add(old)
	list.add(replacement)

	list.remove(old)

	require.Equal(t, 1, list.Len())
	var got Player
	list.Range(func(player Player) bool {
		got = player
		return true
	})
	require.Same(t, replacement, got)
}
