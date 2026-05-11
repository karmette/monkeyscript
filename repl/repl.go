package repl

import(
	"bufio"
	"fmt"
	"io"
	"monkey/lexer"
	"monkey/token"
)

const PROMPT = ">> "

func Start(in io.Reader, out io.Writer) { // takes io
	scanner := bufio.NewScanner(in) // scanning input

	for { // while true loop basically?
		fmt.Printf(PROMPT) // print the  >> to look cool
		scanned := scanner.Scan() // scans entire input by user
		if !scanned { // cancels if scan failed probably
			return
		}

		line := scanner.Text() // extracts text into line
		l := lexer.New(line) // creates a lexer with the input
		for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() { // tok is first token, loops until token type isnt eof, token loops by nexttoken
			fmt.Printf("%+v\n", tok) // simply prints the token that got processed by nexttoken. idk what the + is for yet
		}
	}
}
