package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
)

var wg sync.WaitGroup // usually they are pointers

var signal = []string{"test"}
var mute sync.Mutex //it should be pointer but not in this case

func main() {
	// go greeter("Tanishq")//you said fire a thread for this event but you never say when to some back
	// greeter("Saxena")
	websiteList := []string{"https://api.github.com/users/Tanishq-7777","https://api.github.com/users/akshaymarch7","https://api.github.com/users/hiteshchoudhary","https://youtube.com","https://google.com"} 
	for index,web := range(websiteList){
		go getUser(index,web)
		wg.Add(1)
	}
	wg.Wait()
	fmt.Println(signal)
}

func getUser(i int,url string) {
	defer wg.Done()
	res,err := http.Get(url)

	
	// result,err := io.ReadAll(res.Body)
	if err!= nil{
		log.Fatal(err)
	}
	defer res.Body.Close()
	mute.Lock()
	signal = append(signal,url)
	mute.Unlock()
	fmt.Println(i," -> ",res.StatusCode)
}

// func greeter(s string) {
// 	for i := 0; i < 5; i++ {
// 		time.Sleep(1 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }