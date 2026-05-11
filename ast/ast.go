package ast

/*

AST
- root node interface that stores tokenliteral function that just returns the literal of the token
- statement node that stores an entire statement
- expression node that stores an expression, e.g 5+4, probably stores value as well?
- program that stores the statements as a slice
*/

import "monkey/token"

type Node interface {
	TokenLiteral() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct { // root node of every ast, contains every statement in a slice?
	Statements []Statement
}

func (p *Program) TokenLiteral() string { // bounds check, returns the first statement's tokenliteral
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	} else {
		return ""
	}
}

type LetStatement struct { // let init variable, needs idenifier
	Token token.Token
	Name  *Identifier
	Value Expression // expression attatched after = sign?
}

func (ls *LetStatement) statementNode()       {} // has a statementnode function as it is a statement
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }

type Identifier struct { // identifier is within a let statement, and is an expression because it other statements it produces a value, making it an expression excluding assignment
	Token token.Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
