package neural

import "math/rand/v2"

type Network struct {
	inputs  [3]Node
	neurons [2]Node
	outputs [1]Node
	synapse [8]Synapse
}

type Node struct {
	name  string
	value float64
}

type Synapse struct {
	startNode *Node
	endNode   *Node
	weight    float64
}

func firstNetwork() Network {
	inputs := [3]Node{
		{
			name:  "Pipe Y",
			value: 0,
		},
		{
			name:  "Fish Y",
			value: 0,
		},
		{
			name:  "Pipe X",
			value: 0,
		},
	}

	neurons := [2]Node{
		{
			name:  "Hidden neuron 1",
			value: 0,
		},
		{
			name:  "Hidden neuron 2",
			value: 0,
		},
	}

	outputs := [1]Node{
		{
			name:  "Jump",
			value: 0,
		},
	}

	synapse := [8]Synapse{
		// primeira camada
		{
			startNode: &inputs[0],
			endNode:   &neurons[0],
			weight:    0.5,
		},
		{
			startNode: &inputs[1],
			endNode:   &neurons[0],
			weight:    0.5,
		},
		{
			startNode: &inputs[2],
			endNode:   &neurons[0],
			weight:    0.5,
		},
		{
			startNode: &inputs[0],
			endNode:   &neurons[1],
			weight:    0.5,
		},
		{
			startNode: &inputs[1],
			endNode:   &neurons[1],
			weight:    0.5,
		},
		{
			startNode: &inputs[2],
			endNode:   &neurons[1],
			weight:    0.5,
		},

		// segunda camada
		{
			startNode: &neurons[0],
			endNode:   &outputs[0],
			weight:    0.5,
		},
		{
			startNode: &neurons[1],
			endNode:   &outputs[0],
			weight:    0.5,
		},
	}

	return Network{
		inputs:  inputs,
		neurons: neurons,
		outputs: outputs,
		synapse: synapse,
	}
}

func genNetwork(base Network, mutationTax, mutateChance float64) Network {
	network := base

	for i := range network.synapse {
		mutateRoulette := float64((rand.Int32N(100) + 1) / 100)

		if mutateRoulette < mutateChance {
			continue
		}

		mutateValue := rand.Float64()*(2*mutationTax) - mutationTax

		network.synapse[i].weight += mutateValue
	}

	return network
}

func (self *Network) updateInputs(inputs [3]float64) {

}
