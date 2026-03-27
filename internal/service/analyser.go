package service

import (
	"LogSolver/internal/models"
	"LogSolver/internal/repository"
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

type Analysis struct {
	Message string
	Cause   string
	Fix     string
}

func Process(logs <-chan string, results chan<- Analysis, rdb *redis.Client) {

	for log := range logs {

		if !isError(log) {
			continue
		}

		// règle simple offline
		if strings.Contains(log, "connection refused") {
			results <- Analysis{
				Message: log,
				Cause:   "Service inaccessible",
				Fix:     "Vérifier que le service est démarré et le port correct",
			}
			continue
		}

		//caching redis
		if repository.IsDuplicate(rdb, log) {
			fix, found := repository.GetCachedSolution(rdb, log)

			if found == true {
				results <- Analysis{
					Message: log,
					Cause:   fix.Cause,
					Fix:     fix.Solution,
				}
				continue
			}
		}

		// fallback IA
		resp := Analyze(log)
		//	results <- internal.Build(log, resp)
		err := repository.CacheSolution(rdb, log, resp.Cause, resp.Fix)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func AnalyseLogs(log string, rdb *redis.Client) (*models.Fix, bool) {

	if !isError(log) {
		return &models.Fix{}, false
	}

	//caching redis
	if repository.IsDuplicate(rdb, log) {
		fix, found := repository.GetCachedSolution(rdb, log)

		if found == true {
			res := Analysis{
				Message: log,
				Cause:   fix.Cause,
				Fix:     fix.Solution,
			}

			return &models.Fix{Cause: res.Cause, Solution: res.Fix}, true
		}
	}

	// fallback IA
	resp := Analyze(log)
	err := repository.CacheSolution(rdb, log, resp.Cause, resp.Fix)
	if err != nil {
		fmt.Println(err)
	}
	return &models.Fix{Cause: resp.Cause, Solution: resp.Cause}, false
}

func isError(log string) bool {
	log = strings.ToLower(log)

	return strings.Contains(log, "error") ||
		strings.Contains(log, "panic") ||
		strings.Contains(log, "fatal") ||
		strings.Contains(log, "refused") ||
		strings.Contains(log, "timeout")
}
