package neural

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

const fileNameBest string = "bestIndividual.json"
const fileNameResul string = "results.json"

func SaveNetwork(network Network) error {
	data, err := json.MarshalIndent(network, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileNameBest, data, 0644)
}

func LoadNetwork() *Network {
	var network Network

	data, err := os.ReadFile(fileNameBest)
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

func SaveScore(score uint32, genNumber uint32) error {
	var points [][]uint32

	data, err := os.ReadFile(fileNameResul)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &points); err != nil {
			return err
		}
	}

	points = append(points, []uint32{genNumber, score})

	data, err = json.MarshalIndent(points, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileNameResul, data, 0644)
}

func LoadScoreGraph() ([][]uint32, error) {
	data, err := os.ReadFile(fileNameResul)
	if os.IsNotExist(err) {
		return [][]uint32{}, nil
	}
	if err != nil {
		return nil, err
	}

	var points [][]uint32
	if len(data) == 0 {
		return points, nil
	}

	if err := json.Unmarshal(data, &points); err != nil {
		return nil, err
	}

	return points, nil
}

func ClearRegistres() error {
	if err := os.Remove(fileNameBest); err != nil {
		log.Printf("não foi possível apagar %q: %v", fileNameBest, err)
		return err
	}

	if err := os.Remove(fileNameResul); err != nil {
		log.Printf("não foi possível apagar %q: %v", fileNameResul, err)
		return err
	}

	return nil
}
