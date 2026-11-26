package main

import (
	"os"
	"encoding/csv"
	"math/rand/v2"
	"strconv"
	"runtime"
	"sync"
)


func fisherYates(arr []int, rng *rand.Rand){
	for i:=len(arr)-1; i>=0; i--{
		j:=rng.IntN(i+1) //Random integer in [0,i]
		arr[i], arr[j] = arr[j], arr[i]
	}
}

/*
func test(arr []int, rng *rand.Rand){
	for i:=0; i<len(arr)-1; i++{
		j:=rng.IntN(2) //Random integer in (0,1)
		if j==0{
			arr[i], arr[i+1] = arr[i+1], arr[i]
		}
	}
}
*/


func main(){
	var arrLen int = 52
	var reps int = 10000000

	//This queries how many CPU cores we can use
        workers := runtime.GOMAXPROCS(0)


	f, _ := os.Create("results.csv")
        writer := csv.NewWriter(f)
        defer f.Close()
        defer writer.Flush()

	results := make(chan []string, workers*2)
	var wg sync.WaitGroup
	for worker:=0; worker<workers; worker++{
		wg.Add(1)

		go func(workerID int){
			defer wg.Done()
			//Give each worker it's own random number generator (so we're not using duplicate seeds(?))
			rng := rand.New(rand.NewPCG(
				uint64(workerID+1),
				uint64(workerID+1001),
			))

			arr := make([]int, arrLen)

			for deck:=workerID; deck<reps; deck+=workers{
				for i:=1; i<=arrLen; i++{
					arr[i-1]=i //Set the deck to an ordered deck of cards
				}

				fisherYates(arr, rng) //Shuffle
				//test(arr,rng)

				stringForm := make([]string, arrLen) //Apparently this is necessary to stop goroutines writing on each other's work
				for index, value := range arr{
					stringForm[index] = strconv.Itoa(value)
				}
				//Send result to channel
				results <- stringForm
			}
		}(worker) //Run immediately on each worker
	}

	go func(){
		//Wait for the workers to finish
		wg.Wait()
		//Close the channel
		close(results)
	}()//Run immediately


	for row := range results{
		//Write each row to the CSV
		err := writer.Write(row)
		if err != nil{
			panic(err)
		}
	}


	err := writer.Error()
	if err != nil{
		panic(err)
	}
}
