package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	root := fs.String("root", "../..", "the repository root (registry/ and go/ are under it); the default fits a run from registry/tool")
	_ = fs.Parse(os.Args[2:])

	r, err := Load(filepath.Join(*root, "registry"))
	if err != nil {
		fail(err)
	}
	if err := r.Check().Err(); err != nil {
		fail(err)
	}
	outs, err := Generate(r)
	if err != nil {
		fail(err)
	}
	switch cmd {
	case "check":
		if err := Stale(*root, outs).Err(); err != nil {
			fail(err)
		}
		fmt.Printf("tabula: ok (registry %s, %d namespaces, %d accepted, %d resource types)\n",
			r.Tabula.Version, len(r.Namespaces), len(r.Accepted()), len(r.ResourceTypes))
	case "generate":
		if err := Write(*root, outs); err != nil {
			fail(err)
		}
		for _, o := range outs {
			fmt.Println("tabula: wrote", o.Path)
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: tabula check|generate [-root <repository root>]")
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
