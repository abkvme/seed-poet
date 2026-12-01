// Command seedpoet prints BIP39 seed phrases as rhyming poems, or serves the
// Seed Poet website.
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/abkvme/seed-poet/v2/internal/server"
	"github.com/abkvme/seed-poet/v2/seedpoet"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printUsage()
		return
	}
	switch args[0] {
	case "12", "24":
		n := 12
		if args[0] == "24" {
			n = 24
		}
		p, err := seedpoet.Generate(n)
		if err != nil {
			log.Fatalf("generate: %v", err)
		}
		fmt.Printf("Seed Poet v%s\n\n%s\n", seedpoet.Version, p.Format())
	case "serve":
		addr := "127.0.0.1:8080"
		if len(args) > 1 {
			addr = args[1]
		}
		s, err := server.New()
		if err != nil {
			log.Fatalf("server: %v", err)
		}
		log.Fatal(s.Run(addr))
	case "lastword":
		if err := lastWord(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "version", "-v", "--version":
		fmt.Println(seedpoet.Version)
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Printf(`Seed Poet v%s
BIP39 seed phrases written as rhyming poems.

Usage:
  seedpoet 12                    Print a 12-word poem
  seedpoet 24                    Print a 24-word poem
  seedpoet lastword              Read 11 or 23 words from stdin, print every
                                 valid final (checksum) word
  seedpoet serve [addr]          Serve the website (default 127.0.0.1:8080)
  seedpoet version               Print the version
`, seedpoet.Version)
}

// lastWord reads the words from stdin, never from arguments, so they do not
// land in the shell history or the process list.
func lastWord() error {
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		fmt.Fprintln(os.Stderr, "Type 11, 14, 17, 20 or 23 BIP39 words, then an empty line:")
	}
	sc := bufio.NewScanner(os.Stdin)
	var words []string
	for sc.Scan() {
		line := strings.Fields(strings.ToLower(sc.Text()))
		if len(line) == 0 && len(words) > 0 {
			break // an empty line ends the input
		}
		words = append(words, line...)
	}
	finals, err := seedpoet.FinalWords(words)
	if err != nil {
		return err
	}
	fmt.Printf("%d valid final words for %d words (pick one at random):\n", len(finals), len(words))
	for _, w := range finals {
		fmt.Println(w)
	}
	return nil
}
