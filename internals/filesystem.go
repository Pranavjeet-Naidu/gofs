package internals

import (
	"github.com/hanwen/go-fuse/v2/fs"

	"gofs/types"
)

type UnionRoot struct {
	fs.Inode
	State *types.GoFSState
}

func NewGoFS(state *types.GoFSState) fs.InodeEmbedder {
	return &UnionRoot{
		State: state,
	}
}