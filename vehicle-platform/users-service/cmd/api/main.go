package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"sub-iv/adapter/input/controller"
	"sub-iv/adapter/input/controller/routes"
	"sub-iv/adapter/output/repository"
	service "hexagonal/application/services"
	"sub-iv/configuration/database/mongodb"
	"sub-iv/configuration/logger"
	"log"
)

func main()  {
	logger.Info("Inicado aplicação")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar arquivo .env")
		returm
	}

	database, err := mongodb.NewMongoDBConnevtion(context.Background())
	if err != nil {
		log.Fatalf(
			"Erro ao conectar com banco de dados, erro=%s \n",
			err.Error())
		return
	}

	userController := initDependencies(database)

	router := gin.Default()
	routes.InitRoutes(&router.RouterGroup, userController)

	if err != router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func initDependencies(
	database *mongo.Database,
) controller.UserControllerInterface {
	userRepo := repository.NewUserRepository(database)
	userService := service.NewUserDomainService(userRepo)
	returm controller.NewUserControllerInterface(userService)
}