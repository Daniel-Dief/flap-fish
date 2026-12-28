package neural

import (
	"math"
	"math/rand/v2"
	"slices"
)

type Network struct {
	Inputs  [3]Node
	Neurons [2]Node
	Outputs [1]Node
	Synapse [][]Synapse
}

type Node struct {
	Name  string
	Value float64
	Bias  float64
}

type Synapse struct {
	StartNode *Node
	EndNode   *Node
	Weight    float64
}

func (self *Node) actFunction() {
	x := self.Value
	x += self.Bias
	self.Value = 1 / (1 + math.Exp(-x))
}

func BaseNetwork() *Network {
	n := &Network{
		Inputs: [3]Node{
			{
				Name:  "Pipe X",
				Value: 0,
				Bias:  rand.Float64()*2 - 1,
			},
			{
				Name:  "Pipe Y",
				Value: 0,
				Bias:  rand.Float64()*2 - 1,
			},
			{
				Name:  "Fish Y",
				Value: 0,
				Bias:  rand.Float64()*2 - 1,
			},
		},
		Neurons: [2]Node{
			{
				Name:  "Hidden neuron 1",
				Value: 0,
				Bias:  rand.Float64()*2 - 1,
			},
			{
				Name:  "Hidden neuron 2",
				Value: 0,
				Bias:  rand.Float64()*2 - 1,
			},
		},
		Outputs: [1]Node{
			{
				Name:  "Jump",
				Value: 0,
				Bias:  rand.Float64()*2 - 1,
			},
		},
	}

	n.Synapse = [][]Synapse{
		{

			{
				StartNode: &n.Inputs[0],
				EndNode:   &n.Neurons[0],
				Weight:    rand.Float64()*2 - 1,
			},
			{
				StartNode: &n.Inputs[1],
				EndNode:   &n.Neurons[0],
				Weight:    rand.Float64()*2 - 1,
			},
			{
				StartNode: &n.Inputs[2],
				EndNode:   &n.Neurons[0],
				Weight:    rand.Float64()*2 - 1,
			},
			{
				StartNode: &n.Inputs[0],
				EndNode:   &n.Neurons[1],
				Weight:    rand.Float64()*2 - 1,
			},
			{
				StartNode: &n.Inputs[1],
				EndNode:   &n.Neurons[1],
				Weight:    rand.Float64()*2 - 1,
			},
			{
				StartNode: &n.Inputs[2],
				EndNode:   &n.Neurons[1],
				Weight:    rand.Float64()*2 - 1,
			},
		},
		{
			{
				StartNode: &n.Neurons[0],
				EndNode:   &n.Outputs[0],
				Weight:    rand.Float64()*2 - 1,
			},
			{
				StartNode: &n.Neurons[1],
				EndNode:   &n.Outputs[0],
				Weight:    rand.Float64()*2 - 1,
			},
		},
	}

	return n
}

func GenNetwork(base *Network, mutationTax, mutateChance float64) *Network {
	n := &Network{
		Inputs:  base.Inputs,
		Neurons: base.Neurons,
		Outputs: base.Outputs,
	}

	n.Synapse = [][]Synapse{
		{

			{
				StartNode: &n.Inputs[0],
				EndNode:   &n.Neurons[0],
				Weight:    base.Synapse[0][0].Weight,
			},
			{
				StartNode: &n.Inputs[1],
				EndNode:   &n.Neurons[0],
				Weight:    base.Synapse[0][1].Weight,
			},
			{
				StartNode: &n.Inputs[2],
				EndNode:   &n.Neurons[0],
				Weight:    base.Synapse[0][2].Weight,
			},
			{
				StartNode: &n.Inputs[0],
				EndNode:   &n.Neurons[1],
				Weight:    base.Synapse[0][3].Weight,
			},
			{
				StartNode: &n.Inputs[1],
				EndNode:   &n.Neurons[1],
				Weight:    base.Synapse[0][4].Weight,
			},
			{
				StartNode: &n.Inputs[2],
				EndNode:   &n.Neurons[1],
				Weight:    base.Synapse[0][5].Weight,
			},
		},
		{
			{
				StartNode: &n.Neurons[0],
				EndNode:   &n.Outputs[0],
				Weight:    base.Synapse[1][0].Weight,
			},
			{
				StartNode: &n.Neurons[1],
				EndNode:   &n.Outputs[0],
				Weight:    base.Synapse[1][1].Weight,
			},
		},
	}

	for i := range n.Synapse {
		for j := range n.Synapse[i] {
			mutateRoulette := rand.Float64()

			if mutateRoulette >= mutateChance {
				mutateValue := rand.Float64()*(2*mutationTax) - mutationTax
				n.Synapse[i][j].Weight += mutateValue
			}
		}
	}

	for i := range n.Inputs {
		mutateRoulette := rand.Float64()

		if mutateRoulette >= mutateChance {
			mutateValue := rand.Float64()*(2*mutationTax) - mutationTax
			n.Inputs[i].Bias += mutateValue
		}
	}

	for i := range n.Neurons {
		mutateRoulette := rand.Float64()

		if mutateRoulette >= mutateChance {
			mutateValue := rand.Float64()*(2*mutationTax) - mutationTax
			n.Neurons[i].Bias += mutateValue
		}
	}

	return n
}

func (self *Network) Update(inputs [3]float64) {
	for i, _ := range inputs {
		self.Inputs[i].Value = inputs[i]
	}

	for n := range self.Neurons {
		self.Neurons[n].Value = 0
	}

	for o := range self.Outputs {
		self.Outputs[o].Value = 0
	}

	for i := range self.Synapse {
		var toNormalize []*Node
		for _, s := range self.Synapse[i] {
			sum := s.StartNode.Value * s.Weight

			s.EndNode.Value += sum

			if !slices.Contains(toNormalize, s.EndNode) {
				toNormalize = append(toNormalize, s.EndNode)
			}
		}

		for n := range toNormalize {
			toNormalize[n].actFunction()
		}
	}
}

func (self *Network) OutPuts() [1]bool {
	var r [1]bool

	for i, out := range self.Outputs {
		r[i] = out.Value >= 0.5
	}

	return r
}
