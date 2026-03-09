package network

import (
	"fmt"
	"perryos/services/eventbus"
)

type NetworkService struct {
	bus *eventbus.Bus
}

func NewNetworkService(bus *eventbus.Bus) *NetworkService {
	return &NetworkService{
		bus: bus,
	}
}

func (n *NetworkService) Start() {

	ch := make(chan eventbus.Event)

	n.bus.Subscribe("system_start", ch)

	go func() {
		for event := range ch {

			fmt.Println("Network Service received event:", event.Type)

			if event.Type == "system_start" {
				n.initializeNetwork()
			}
		}
	}()
}

func (n *NetworkService) initializeNetwork() {
	fmt.Println("Initializing network stack...")
}