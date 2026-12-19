//go:build !unix

package main

import "os"

func inheritSlimOwner(string, os.FileInfo) error { return nil }
