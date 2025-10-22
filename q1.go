package main

import(
	"fmt"
	"sync"
)

func q1() {
	var wg sync.WaitGroup

	jobs := make(chan int)

	go func(){
		// worker(1, jobs, &wg)
		for r := range jobs {
			fmt.Println("Resultado:", r)
		}
	}()

	wg.Add(1)
	go func(){
		for i := 1; i <= 10; i++ {
			jobs <- i
		}
		wg.Done()
	} ()

	wg.Add(1)
	go func(){
		for i := 11; i <= 20; i++ {
			jobs <- i
		}
		wg.Done()
	} ()

	wg.Wait()
	close(jobs)


	fmt.Println("fim")
	}