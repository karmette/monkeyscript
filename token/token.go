package token
/*

Token
- Just a simple struct that stores a type and a literal of whats inside the token
- has enums for all the TokenTypes
- holds keywords list and Lookup to match keywords and assigns them to correct type
- does not handle identifying tokentypes, only stores (unless its lookup)

*/
type TokenType string

type Token struct { // all tokens have a type and a literal for general tokens such as identifiers
	Type    TokenType
	Literal string
}

var keywords = map[string]TokenType{ // keywords used in language with their own tokentype
	"fn":  FUNCTION,
	"let": LET,
	"true": TRUE,
	"false": FALSE,
	"if": IF,
	"else": ELSE,
	"return": RETURN,
}

func LookupIdent(ident string) TokenType { // lookup against keywords, if found use that type, otherwise is general identifier
	tok, ok := keywords[ident]
	if ok {
		return tok
	}
	return IDENT
}

const ( // all tokentypes and its string, probably for debug?
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	IDENT = "IDENT"
	INT   = "INT"
	// operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	BANG     = "!"
	ASTERISK = "*"
	SLASH    = "/"

	LT = "<"
	GT = "<"

	EQ = "=="
	NOT_EQ = "!="

	COMMA     = ","
	SEMICOLON = ";"

	LPAREN = "("
	RPAREN = ")"

	LBRACE = "{"
	RBRACE = "}"
	// keywords
	FUNCTION = "FUNCTION"
	LET      = "LET"
	TRUE     = "TRUE"
	FALSE    = "FALSE"
	IF       = "IF"
	ELSE     = "ELSE"
	RETURN   = "RETURN"
)

