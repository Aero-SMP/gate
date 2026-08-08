package config

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"go.minekube.com/gate/pkg/edition/java/proto/util"
	"go.minekube.com/gate/pkg/gate/proto"
)

func TestKnownPacksAllowsLargeModpack(t *testing.T) {
	want := make([]KnownPack, 87)
	for i := range want {
		want[i] = KnownPack{Namespace: "mod", Id: "pack", Version: "1"}
	}

	ctx := &proto.PacketContext{Direction: proto.ServerBound}
	var encoded bytes.Buffer
	require.NoError(t, (&KnownPacks{Packs: want}).Encode(ctx, &encoded))

	var got KnownPacks
	require.NoError(t, got.Decode(ctx, &encoded))
	require.Equal(t, want, got.Packs)
}

func TestKnownPacksRejectsAboveLimit(t *testing.T) {
	var encoded bytes.Buffer
	util.PWriteVarInt(&encoded, MaxLengthPacks+1)

	var packs KnownPacks
	err := packs.Decode(&proto.PacketContext{Direction: proto.ServerBound}, &encoded)
	require.ErrorIs(t, err, ErrTooManyPacks)
}
