package main

import (
	//"flag"
	"fmt"
	"log"
	"os"

	"gofs/internals"
 	"gofs/types"

	"github.com/hanwen/go-fuse/v2/fs"
)

 

func main() {
	if len(os.Args) < 4 {
		fmt.Printf("usage: %s <lower_dir> <upper_dir> <mount_point>\n", os.Args[0])
		os.Exit(1)
	}

	state := &types.GoFSState {
		LowerDir: os.Args[1],
		UpperDir: os.Args[2],
	}

	mountPoint := os.Args[3]

	goFS := internals.NewGoFS(state)

	opts := &fs.Options{}
	opts.Debug = false // true for debugging, will be false later. True shows all FUSE syscalls
	
	server, err := fs.Mount(mountPoint, goFS, opts)
	if err != nil {
		log.Fatalf("mount fail: %v\n", err)
	}

	fmt.Printf("Mounted GoFS at %s\n", mountPoint)
	fmt.Printf("LowerDir: %s, UpperDir: %s\n", state.LowerDir, state.UpperDir)

	server.Wait()
}
