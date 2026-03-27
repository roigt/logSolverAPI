package main

import (
	"LogSolver/internal/config"
	"LogSolver/internal/middleware"
	"LogSolver/internal/repository"
	"LogSolver/internal/service"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	service.LoadEnv() //chargé les variables d'environnement

	//lancer la base de données
	dbStore := repository.DbStore{}
	err := dbStore.Open()
	handleError(err)

	defer func(dbStore *repository.DbStore) {
		err = dbStore.Close()
		handleError(err)
	}(&dbStore)

	redisClient := repository.NewRedis()
	defer func(redisClient *redis.Client) {
		err = redisClient.Close()
		handleError(err)
	}(redisClient)

	err = repository.ClearAllCache(redisClient) //libère tout le cache au démarrage
	handleError(err)

	go middleware.CleanupUsers() //libérer la mémoire du ratelimit toute les 3 minutes en background

	router := newRouter(&dbStore, redisClient, time.Second, 5)

	err = router.Run(config.HTTPListenAddr())
	handleError(err)
}

func handleError(err error) {
	if err != nil {
		fmt.Println(err)
	}
}
