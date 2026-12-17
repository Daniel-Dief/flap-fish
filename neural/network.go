package neural

import (
	"math"
	"math/rand/v2"
)

type Network struct {
	inputs  [3]Node
	neurons [2]Node
	outputs [1]Node
	synapse [][]Synapse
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

func (self *Node) actFunction() {
	x := self.value
	// Mais pra frente podemos inserir o Bias aqui
	// x += self.bias
	// Na geração dele deveremos levar enconta a possivel mutação desta variavel tambem
	self.value = 1 / (1 + math.Exp(-x))
}

func FirstNetwork() *Network {
	n := &Network{
		inputs: [3]Node{
			{
				name:  "Pipe X",
				value: 0,
			},
			{
				name:  "Pipe Y",
				value: 0,
			},
			{
				name:  "Fish Y",
				value: 0,
			},
		},
		neurons: [2]Node{
			{
				name:  "Hidden neuron 1",
				value: 0,
			},
			{
				name:  "Hidden neuron 2",
				value: 0,
			},
		},
		outputs: [1]Node{
			{
				name:  "Jump",
				value: 0,
			},
		},
	}

	n.synapse = [][]Synapse{
		{

			{
				startNode: &n.inputs[0],
				endNode:   &n.neurons[0],
				weight:    0.5,
			},
			{
				startNode: &n.inputs[1],
				endNode:   &n.neurons[0],
				weight:    0.5,
			},
			{
				startNode: &n.inputs[2],
				endNode:   &n.neurons[0],
				weight:    0.5,
			},
			{
				startNode: &n.inputs[0],
				endNode:   &n.neurons[1],
				weight:    0.5,
			},
			{
				startNode: &n.inputs[1],
				endNode:   &n.neurons[1],
				weight:    0.5,
			},
			{
				startNode: &n.inputs[2],
				endNode:   &n.neurons[1],
				weight:    0.5,
			},
		},
		{
			{
				startNode: &n.neurons[0],
				endNode:   &n.outputs[0],
				weight:    0.5,
			},
			{
				startNode: &n.neurons[1],
				endNode:   &n.outputs[0],
				weight:    0.5,
			},
		},
	}

	return n
}

func GenNetwork(base *Network, mutationTax, mutateChance float64) *Network {
	network := &Network{
		inputs:  base.inputs,
		neurons: base.neurons,
		outputs: base.outputs,
		synapse: make([][]Synapse, len(base.synapse)),
	}

	for layer := range base.synapse {
		network.synapse[layer] = make([]Synapse, len(base.synapse[layer]))
		copy(network.synapse[layer], base.synapse[layer])
	}

	for layer := range network.synapse {
		for i := range network.synapse[layer] {
			s := &network.synapse[layer][i]
			s.startNode = nodeInNetwork(base, network, s.startNode)
			s.endNode = nodeInNetwork(base, network, s.endNode)
		}
	}

	for i := range network.synapse {
		for j := range network.synapse[i] {
			mutateRoulette := rand.Float64()

			if mutateRoulette >= mutateChance {
				mutateValue := rand.Float64()*(2*mutationTax) - mutationTax
				network.synapse[i][j].weight += mutateValue
			}
		}
	}

	return network
}

func nodeInNetwork(base, network *Network, node *Node) *Node {
	for i := range base.inputs {
		if node == &base.inputs[i] {
			return &network.inputs[i]
		}
	}
	for i := range base.neurons {
		if node == &base.neurons[i] {
			return &network.neurons[i]
		}
	}
	for i := range base.outputs {
		if node == &base.outputs[i] {
			return &network.outputs[i]
		}
	}
	return node
}

func (self *Network) Update(inputs [3]float64) {
	for i, _ := range inputs {
		self.inputs[i].value = inputs[i]
	}

	for n := range self.neurons {
		self.neurons[n].value = 0
	}

	for o := range self.outputs {
		self.outputs[o].value = 0
	}

	for i := range self.synapse {
		var toNormalize []*Node
		for _, s := range self.synapse[i] {
			sum := s.startNode.value * s.weight

			s.endNode.value += sum

			if !containsNode(toNormalize, s.endNode) {
				toNormalize = append(toNormalize, s.endNode)
			}
		}

		for n := range toNormalize {
			toNormalize[n].actFunction()
		}
	}
}

func (self *Network) OutPuts() [1]bool {
	var r [1]bool

	for i, out := range self.outputs {
		r[i] = out.value >= 0.5
	}

	return r
}
