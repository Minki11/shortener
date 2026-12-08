package worker

import (
	"log"
	"shortener/internal/repository"
	"sync"
)

func StartClicksWorkers(repo *repository.LinkRepo, queue chan string, count int) *sync.WaitGroup {
	var wg sync.WaitGroup
	wg.Add(count)

	for i := 1; i <= count; i++ {
		go func(workerID int) {
			defer wg.Done()
			for code := range queue {
				if err := repo.IncrementClicks(code); err != nil {
					log.Printf("[Worker %d] Ошибка обновления клика для %s: %v", workerID, code, err)
				}
			}
			log.Printf("[Worker %d] Остановлен", workerID)
		}(i)
	}

	return &wg
}
