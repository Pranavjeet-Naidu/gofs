package internals

import (
	"github.com/hanwen/go-fuse/v2/fs"

	"gofs/types"
)

type GoFSRoot struct {
	fs.Inode
	State *types.GoFSState
}

func NewGoFS(state *types.GoFSState) fs.InodeEmbedder {
	return &GoFSRoot{
		State: state,
	}
}

type GoFSFile struct {
	fs.Inode
	ResolvedPath string
	State        *types.GoFSState
}