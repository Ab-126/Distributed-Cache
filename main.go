package main

import (
	"context"
	"distributed-cache/cache"
	"distributed-cache/client"
	"flag"
	"log"
	"time"
)

func main() {
	var (
		listenAddr = flag.String("listenaddr", ":3000", "listen address of the server")
		leaderAddr = flag.String("leaderaddr", "", "listen address of the leader")
	)

	flag.Parse()

	opts := ServerOpts{
		ListenAddr: *listenAddr,
		IsLeader:   len(*leaderAddr) == 0,
		LeaderAddr: *leaderAddr,
	}

	go func() {
		time.Sleep(time.Second * 2)
		client, err := client.New(":3000", client.Options{})
		if err != nil {
			log.Fatal(err)
		}

		for i := 0; i < 10; i++ {
			sendCommand(client)
			time.Sleep(time.Millisecond * 200)
		}

		client.Close()
	}()

	server := NewServer(opts, cache.New())
	server.Start()
}

func sendCommand(c *client.Client) {
	_, err := c.Set(context.Background(), []byte("foo"), []byte("Bar"))
	if err != nil {
		log.Fatal(err)
	}
}
