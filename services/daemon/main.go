package main

import (
	"perryos/services/eventbus"
	"perryos/services/network"
)

func main() {

	bus := eventbus.NewBus()

	netService := network.NewNetworkService(bus)

	netService.Start()

	bus.Publish(eventbus.Event{
		Type: "system_start",
	})

	for {
	}
}
