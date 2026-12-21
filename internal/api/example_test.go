package api_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/api"
)

func ExampleNewBrokerWithBuffer() {
	broker := api.NewBrokerWithBuffer(128)
	fmt.Printf("Subscriber count: %d\n", broker.SubscriberCount())
	// Output:
	// Subscriber count: 0
}
