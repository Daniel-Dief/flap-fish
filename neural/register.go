package neural

import (
	"encoding/json"
	"fmt"
	"os"
)

const filename string = "bestIndividual.json"

func SaveNetwork(network Network) error {
	data, err := json.MarshalIndent(network, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func LoadNetwork() *Network {
	var network Network

	data, err := os.ReadFile(filename)
	if err != nil {
		network = *BaseNetwork()
		fmt.Println(err)
		return &network
	}

	err = json.Unmarshal(data, &network)
	if err != nil {
		network = *BaseNetwork()
		fmt.Println(err)
		return &network
	}

	return &network
}
