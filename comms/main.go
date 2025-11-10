// Explore different typs of communication between microservices

package main

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go"
)

type Publisher interface{}
type Subscriber interface{}

func natsPublisher(ctx context.Context) (Publisher, error) {
	nc, err := nats.Connect("")

	if err != nil {
		return nil, err
	}

	return nc, nil
}

func natsSubscriber(ctx context.Context) (Publisher, error) {
	return nil, nil
}

func main() {
	ctx := context.Background()
	defer ctx.Done()

	_, err := natsPublisher(ctx)
	if err != nil {
		fmt.Println("Error in creating publisher")
	}

	_, err = natsSubscriber(ctx)
	if err != nil {
		fmt.Println("Error in creating subscriber")
	}

}
