package lexer

import "monkey/token"

/*
Lexer
- takes in the code (probably a line in most cases?)
- reads it by taking note of position index, next position, and character at position
- lexes tokens by identifying keywords, words, numbers, or special operators
*/

type Lexer struct { // input - the entire code; position is where we are, readposition is next pos peek, ch is the byte our position is looking at
	input        string
	position     int
	readPosition int
	ch           byte
}

func New(input string) *Lexer { // input is just the code as a single string
	l := &Lexer{input: input} // init new lexer with input
	l.readChar()              // to get the first character into position as initial starting phase
	return l
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0 // set the ch to nul, ending ts
	} else {
		l.ch = l.input[l.readPosition] // reads the char and puts int ch
	}
	l.position = l.readPosition // increments pos
	l.readPosition += 1         // increments rpos
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token
	l.skipWhitespace() // skip all whitespace till next readable token
	switch l.ch { // checks the char and identifies the token
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.EQ, Literal: string(ch) + string(l.ch)}
		} else {
			tok = newToken(token.ASSIGN, l.ch)
		}
	case ';':
		tok = newToken(token.SEMICOLON, l.ch)
	case '(':
		tok = newToken(token.LPAREN, l.ch)
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case '+':
		tok = newToken(token.PLUS, l.ch)
	case '{':
		tok = newToken(token.LBRACE, l.ch)
	case '}':
		tok = newToken(token.RBRACE, l.ch)
	case '-':
		tok = newToken(token.MINUS, l.ch)
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.NOT_EQ, Literal: string(ch) + string(l.ch)}
		} else {
			tok = newToken(token.BANG, l.ch)
		}
	case '/':
		tok = newToken(token.SLASH, l.ch)
	case '*':
		tok = newToken(token.ASTERISK, l.ch)
	case '<':
		tok = newToken(token.LT, l.ch)
	case '>':
		tok = newToken(token.GT, l.ch)
	case 0: // if we reached end of the file, our readchar function will give 0 into ch
		tok.Literal = ""
		tok.Type = token.EOF
	default: // none of the above, meaning its probably a word
		if isLetter(l.ch) { // check if its a letter, meaning its a keyword/identifier
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)
			return tok // early reset because readIdentifier skips past the word it just read
		} else if isDigit(l.ch) { // same thing but for a number, doesn't support floats
			tok.Type = token.INT
			tok.Literal = l.readNumber()
			return tok
		} else { // illegal token, idk how u would get here unless u type weird symbols
			tok = newToken(token.ILLEGAL, l.ch)
		}
	}
	l.readChar()
	return tok
}

func newToken(tokenType token.TokenType, ch byte) token.Token { // helper function that creates a token with the enum and literal (given as byte)
	return token.Token{Type: tokenType, Literal: string(ch)}
}

func (l *Lexer) peekChar() byte { // helper function to look ahead using readposition, out of bounds check at start defaults to 0
	if l.readPosition >= len(l.input) {
		return 0
	} else {
		return l.input[l.readPosition]
	}
}

func (l *Lexer) readIdentifier() string { // reads a word, eats letters and increments lexer position and saves old position until we hit non letter, then returns that list slice
	position := l.position
	for isLetter(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}
func isLetter(ch byte) bool { // checks ascii
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func (l *Lexer) readNumber() string { // same thing as readidentifier but for digits
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}
func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func (l *Lexer) skipWhitespace() { // readchars (eats ch and positions) until no more whitespace
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}
