package main

import "fmt"

func main() {
	clargs := CLI{dbg: false, idict: make([]string, 0)}
	clargs.Parse_args()
	if clargs.dbg {
		fmt.Println(clargs)
	}
	vocab := build_vocab(clargs)
	if clargs.dbg {
		fmt.Println(vocab)
	}
	trie := build_Trie(vocab)

}
