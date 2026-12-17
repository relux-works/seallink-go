// Command seallink reads one byte stream from stdin and reports transport integrity.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/relux-works/seallink-go/content"
)

func main() {
	limit := flag.Int64("max", 131072, "maximum bytes for the expected object")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "usage: seallink [-max BYTES] CONTENT_ADDR < file") }
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	addr, err := content.Parse(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	data, err := content.Check(os.Stdin, addr, *limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("MATCH bytes=%d sha256=%s assurance=bytes-only\n", len(data), addr)
}
