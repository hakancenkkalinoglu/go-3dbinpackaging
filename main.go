package main

import (
	"fmt"
	"math/rand"

	"github.com/MaxHalford/eaopt"
	"github.com/gedex/bp3d"
)

var AllItems []*bp3d.Item

type PackingOrder []int

func (po PackingOrder) Evaluate() (float64, error) {
	p := bp3d.NewPacker()

	for i := 1; i <= 10; i++ {
		p.AddBin(bp3d.NewBin(fmt.Sprintf("Konteyner %d", i), 10, 15, 20, 100))
	}

	for _, idx := range po {
		p.AddItem(AllItems[idx])
	}

	p.Pack()

	cost := 0.0

	for _, b := range p.Bins {
		if len(b.Items) > 0 {
			cost += 1000.0
		}
	}

	unfitCount := len(p.UnfitItems)
	cost += float64(unfitCount * 50000)

	for _, b := range p.Bins {
		totalWeight := 0.0
		for _, item := range b.Items {
			totalWeight += item.Weight
		}

		if totalWeight > b.MaxWeight {
			overload := totalWeight - b.MaxWeight
			cost += overload * 500.0
		}
	}

	return cost, nil
}

func (po PackingOrder) Mutate(rng *rand.Rand) {
	if len(po) < 2 {
		return
	}
	i := rng.Intn(len(po))
	j := rng.Intn(len(po))
	po[i], po[j] = po[j], po[i]
}

func (po PackingOrder) Crossover(Y eaopt.Genome, rng *rand.Rand) {
	po2 := Y.(PackingOrder)
	if len(po) < 2 {
		return
	}
	point := rng.Intn(len(po)-1) + 1

	for i := point; i < len(po); i++ {
		po[i], po2[i] = po2[i], po[i]
	}
}

func (po PackingOrder) Clone() eaopt.Genome {
	clone := make(PackingOrder, len(po))
	copy(clone, po)
	return clone
}

type MyItem struct {
	*bp3d.Item
	Priority  int
	IsFragile bool
}

func main() {
	AllItems = []*bp3d.Item{
		bp3d.NewItem("Item 1", 2, 2, 1, 2),
		bp3d.NewItem("Item 2", 3, 3, 2, 3),
		bp3d.NewItem("Item 3", 3, 3, 2, 3),
		bp3d.NewItem("Item 4", 3, 3, 2, 3),
		bp3d.NewItem("Item 5", 3, 3, 2, 3),
		bp3d.NewItem("Item 6", 3, 3, 2, 2),
		bp3d.NewItem("Item 7", 3, 3, 2, 5),
		bp3d.NewItem("Item 8", 3, 3, 2, 5),
		bp3d.NewItem("Item 9", 3, 3, 2, 5),
		bp3d.NewItem("Item 10", 3, 3, 2, 5),
		bp3d.NewItem("Item 11", 3, 3, 2, 5),
		bp3d.NewItem("Item 12", 3, 3, 2, 5),
		bp3d.NewItem("Item 13", 3, 3, 2, 2),
		bp3d.NewItem("Item 14", 3, 3, 2, 2),
		bp3d.NewItem("Item 15", 3, 3, 2, 2),
		bp3d.NewItem("Item 16", 3, 3, 2, 2),
		bp3d.NewItem("Item 17", 3, 3, 2, 100),
		bp3d.NewItem("Item 18", 3, 3, 2, 100),
		bp3d.NewItem("Item 19", 3, 3, 2, 100),
		bp3d.NewItem("Item 20", 3, 3, 2, 100),
		bp3d.NewItem("Item 21", 3, 3, 2, 100),
		bp3d.NewItem("Item 22", 3, 3, 2, 100),
		bp3d.NewItem("Item 23", 3, 3, 2, 100),
	}

	conf := eaopt.NewDefaultGAConfig()
	conf.NPops = 1
	conf.PopSize = 50
	conf.NGenerations = 20
	conf.ParallelEval = true

	conf.Model = eaopt.ModGenerational{
		Selector: eaopt.SelTournament{NContestants: 3},
		MutRate:  0.1,
	}

	var createGenome = func(rng *rand.Rand) eaopt.Genome {
		order := make(PackingOrder, len(AllItems))
		for i := range order {
			order[i] = i
		}
		rng.Shuffle(len(order), func(i, j int) {
			order[i], order[j] = order[j], order[i]
		})
		return order
	}

	ga, err := conf.NewGA()
	if err != nil {
		fmt.Println("GA Ayar Hatası:", err)
		return
	}

	ga.Callback = func(ga *eaopt.GA) {
		fmt.Printf("Jenerasyon %d | En İyi Puan (Maliyet): %.2f\n", ga.Generations, ga.HallOfFame[0].Fitness)
	}

	fmt.Println("Evolution stating")
	err = ga.Minimize(createGenome)
	if err != nil {
		fmt.Println("Evrim Hatası:", err)
		return
	}

	fmt.Println("\n--- EVOLUTİON COMPLITED ---")
	bestGenome := ga.HallOfFame[0].Genome.(PackingOrder)
	fmt.Println("Best SEQ:", bestGenome)

}

func displayPacked(bins []*bp3d.Bin) {
	for _, b := range bins {
		fmt.Println(b)
		fmt.Println(" packed items:")
		for _, i := range b.Items {
			fmt.Println("  ", i)
		}
	}
}

func calculateFitness(b *bp3d.Bin, maxScore float64) float64 {
	score := maxScore

	totalItemVolume := 0.0
	for _, item := range b.Items {
		totalItemVolume += float64(item.Width * item.Height * item.Depth)
	}
	binVolume := float64(b.Width * b.Height * b.Depth)
	volumeUsageRatio := totalItemVolume / binVolume

	volumePenalty := (1.0 - volumeUsageRatio) * 20.0
	score -= volumePenalty

	for _, item := range b.Items {

		posY := float64(item.Position[1])
		posZ := float64(item.Position[2])

		if item.Weight > 50 && posY > float64(b.Height)/2 {
			score -= 10.0
		}

		isVIP := item.Name == "VIP_Item"

		if isVIP && posZ < float64(b.Depth)/2 {
			score -= 15.0
		}
	}

	totalWeight := 0.0
	for _, item := range b.Items {
		totalWeight += item.Weight
	}

	if totalWeight > b.MaxWeight {

		penalty := (totalWeight - b.MaxWeight) * 5.0
		score -= penalty
	}

	if score < 0 {
		score = 0
	}
	return score
}
