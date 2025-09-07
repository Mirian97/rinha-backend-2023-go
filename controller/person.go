package controller

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Mirian97/rinha-backend-2023/model"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func ValidatePersonFields(conn *pgx.Conn, person model.Person) bool {
	if person.Nome == "" ||	len(person.Nome) > 100 {
		return false
	}
	if person.Nascimento.ToTime().IsZero() {
		return false
	}
	if len(person.Stack) > 0 {
		for _, s := range person.Stack {
			if len(s) > 32 {
				return false
			}
		}
	}
	if person.Apelido == "" || len(person.Apelido) > 32 {
		return false
	}
	var personIdWirhSameSurname string
	err := conn.QueryRow(
		context.Background(),
		"SELECT id FROM people WHERE apelido = $1",
		person.Apelido,
	).Scan(&personIdWirhSameSurname)
	if err == nil && personIdWirhSameSurname != "" {
		return false
	}
	return true
}

func CreatePerson(c *gin.Context, conn *pgx.Conn) {
	var person model.Person;
	if err:= c.ShouldBindJSON(&person); err != nil {
		c.Status(400)
		return
	}
	if !ValidatePersonFields(conn, person) {
		c.Status(400)
		return
	}
	query := `
		INSERT INTO people (apelido, nome, nascimento, stack)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	var insertedID string
	err:= conn.QueryRow(
		context.Background(),
		query,
		person.Apelido,
		person.Nome,
		person.Nascimento.ToTime().Format("2006-01-02"),
		person.Stack).Scan(&insertedID)

	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Error creating person: %v", err)})
		return
	}
	c.Header("Location", fmt.Sprintf("/pessoas/%s", insertedID))
	c.Status(201)
}

func GetPerson(c *gin.Context, conn *pgx.Conn){
	id := c.Param("id")
	if id == "" {
		c.Status(400)
		return
	}
	var person model.Person
	var nascimento time.Time
	err := conn.QueryRow(
		context.Background(),
		"SELECT id, nome, apelido, nascimento, stack FROM people WHERE id = $1",
		id).Scan(
			&person.ID,
			&person.Nome,
			&person.Apelido,
			&nascimento,
			&person.Stack)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.Status(404)
			return
		}
		c.Status(500)
		return
	}
	person.Nascimento = model.Date(nascimento)
	c.JSON(200, person)
}

func SearchPeople(c *gin.Context, conn *pgx.Conn) {
	query := c.Query("t")
	if query == "" {
		c.Status(400)
		return
	}
	rows,err := conn.Query(
		context.Background(),
		"SELECT id, nome, apelido, nascimento, stack FROM people WHERE apelido ILIKE $1 OR nome ILIKE $1 OR stack @> ARRAY[$2]::text[]",
		fmt.Sprintf("%%%s%%", query),
		query)
	if err != nil {
		c.Status(500)
		return
	}
	c.JSON(200, mapRowsToPeople(rows))
}

func CountPeople(c *gin.Context, conn *pgx.Conn) {
	var count int
	err := conn.QueryRow(
		context.Background(),
		"SELECT COUNT(*) FROM people",
	).Scan(&count)
	if(err != nil) {
		c.Status(500)
		return
	}
	c.JSON(200, count)
}

func mapRowsToPeople(rows pgx.Rows) ([]model.Person) {
	defer rows.Close()
	var people []model.Person
	for rows.Next() {
		var p model.Person
		var nascimento time.Time
		err := rows.Scan(&p.ID, &p.Nome, &p.Apelido, &nascimento, &p.Stack)
		if err != nil {
				log.Printf("Error scanning row in mapRowsToPeople: %v\n", err)
				continue
		}
		p.Nascimento = model.Date(nascimento)
		people = append(people, p)
	}
	return people
}
