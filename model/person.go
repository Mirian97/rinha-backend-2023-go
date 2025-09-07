package model

type Person struct {
	ID 					string 		`json:"id" db:"id"`
	Nome 				string		`json:"nome" db:"nome"`
	Apelido 		string		`json:"apelido" db:"apelido"`
	Nascimento 	Date			`json:"nascimento" db:"nascimento"`
	Stack 			[]string	`json:"stack" db:"stack"`
}
