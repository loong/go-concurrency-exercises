//////////////////////////////////////////////////////////////////////
//
// Given is a producer-consumer scenario, where a producer reads in
// tweets from a mockstream and a consumer is processing the
// data. Your task is to change the code so that the producer as well
// as the consumer can run concurrently
//

package main

import (
	"fmt"
	"time"
)

func producer(stream Stream, tc chan<- *Tweet) {
	defer close(tc)
	for {
		tweet, err := stream.Next()
		if err == ErrEOF {
			return
		}
		tc <- tweet
	}
}

func consumer(tweets []*Tweet) {
	for _, t := range tweets {
		if t.IsTalkingAboutGo() {
			fmt.Println(t.Username, "\ttweets about golang")
		} else {
			fmt.Println(t.Username, "\tdoes not tweet about golang")
		}
	}
}

func main() {
	start := time.Now()
	stream := GetMockStream()

	tweetChan := make(chan *Tweet, 10)
	// Producer
	go producer(stream, tweetChan)

	//wg := sync.WaitGroup{}
	// Consumer
	for tweet := range tweetChan {
		consumer([]*Tweet{tweet})
	}

	//consumer(tweets)
	//wg.Wait()

	fmt.Printf("Process took %s\n", time.Since(start))
}
