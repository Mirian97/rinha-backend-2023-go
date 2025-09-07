package main

import (
	"context"

	"github.com/Mirian97/rinha-backend-2023/controller"
	"github.com/Mirian97/rinha-backend-2023/db"
	"github.com/gin-gonic/gin"
)

func main(){
	conn := db.Connect()
	defer conn.Close(context.Background())

	router := gin.Default()

	router.GET("/ping", func(c* gin.Context){
		c.String(200, "pong")
	})
	router.POST("/pessoas", func(c* gin.Context) {
		controller.CreatePerson(c, conn)
	})
	router.GET("/pessoas/:id", func(c* gin.Context) {
		controller.GetPerson(c, conn)
	})
	router.GET("/pessoas", func(c* gin.Context) {
		controller.SearchPeople(c, conn)
	})
	router.GET("/contagem-pessoas", func(c* gin.Context) {
		controller.CountPeople(c, conn)
	})

	router.Run(":5689")
}

