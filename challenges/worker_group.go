package challenges

import (
	"fmt"
	"time"
)

func Worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d started job %d\n", id, job)
		time.Sleep(time.Second)
		fmt.Printf("Worker %d finished job %d\n", id, job)
		results <- job * 2
	}
}

func WorkerGroup() {
	const numberWorkers = 3
	const numberJobs = 5

	jobs := make(chan int, 3)
	results := make(chan int, 5)

	for i := 1; i <= numberWorkers; i++ {
		go Worker(i, jobs, results)
	}

	for i := 1; i <= numberJobs; i++ {
		jobs <- i
	}

	close(jobs)

	for i := 1; i <= numberJobs; i++ {
		fmt.Println(<-results)
	}

	close(results)
}
