package parser

import (
	"fmt"
	"monkey/ast"
	"monkey/lexer"
	"monkey/token"
)

/*

Parser
- parses the ast
takes in a lexer
tracks the entire current token and next token (e.g 5; means the expression equates to 5 because semicolon indicates
end of statement)

*/

type Parser struct {
	l *lexer.Lexer

	curToken  token.Token
	peekToken token.Token

	prefixParseFns map[token.TokenType]prefixParseFn
	infixParseFns map[token.TokenType]infixParseFn

	errors []string
}

func New(l *lexer.Lexer) *Parser { // Create new parser w/ a Lexer
	p := &Parser{
		l:      l,
		errors: []string{},
	} // set lexer passed in as lexer in parser

	p.nextToken() // calling twice so that curToken and peekToken are both set
	p.nextToken()

	return p
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression // the input here is the other side of the operation
)

func (p *Parser) registerPrefix(tokenType token.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}
func (p *Parser) registerInfix(tokenType token.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken() // just grabs the token from the lexer
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}              // creates program struct thing
	program.Statements = []ast.Statement{} //

	for !p.curTokenIs(token.EOF) { // nexttokens while the token isnt eof
		stmt := p.parseStatement() // runs a parsestatement to get the statement parsed
		if stmt != nil {
			program.Statements = append(program.Statements, stmt) // adds parsed statements to statement
		}
		p.nextToken()
	}
	return program
}

func (p *Parser) parseStatement() ast.Statement { // switch branch for different types of statements
	switch p.curToken.Type {
	case token.LET: // confirm its a let as first token
		return p.parseLetStatement()
	case token.RETURN:
		return p.parseReturnStatement()
	default:
		return nil
	}
}

func (p *Parser) parseLetStatement() *ast.LetStatement {
	stmt := &ast.LetStatement{Token: p.curToken}
	if !p.expectPeek(token.IDENT) { // expect peek confirms next token is ident, then moves on
		return nil
	}

	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal} // curtoken = identifier now

	if !p.expectPeek(token.ASSIGN) { // peek confirms after identifier is =
		return nil
	}

	for !p.curTokenIs(token.SEMICOLON) { // skips expression till semicolon
		p.nextToken()
	}
	return stmt
}

func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	stmt := &ast.ReturnStatement{Token: p.curToken}
	p.nextToken()
	if !p.curTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return stmt
}

func (p *Parser) expectPeek(t token.TokenType) bool { // expects a peek and moves on
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		p.peekError(t)
		return false
	}
}

func (p *Parser) peekError(t token.TokenType) { // store formatted error string into errors
	msg := fmt.Sprintf("expected next token to be %s, got %s instead", t, p.peekToken.Type)
	p.errors = append(p.errors, msg)
}

func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return t == p.peekToken.Type
}

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return t == p.curToken.Type
}
