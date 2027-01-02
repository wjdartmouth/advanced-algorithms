package mst

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func validationEdges(triples [][3]int64) []Edge {
	edges := make([]Edge, 0, len(triples))
	for _, e := range triples {
		edges = append(edges, Edge{int(e[0]), int(e[1]), e[2]})
	}
	return edges
}

func TestSharedForestValidationCases(t *testing.T) {
	raw, err := os.ReadFile("../../fixtures/forest_validation.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name          string
		N             int
		Edges, Forest [][3]int64
		Error         string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			edges, forest := validationEdges(c.Edges), validationEdges(c.Forest)
			beforeEdges := append([]Edge{}, edges...)
			beforeForest := append([]Edge{}, forest...)
			err := ValidateForest(c.N, edges, forest)
			if c.Error == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.Error) {
				t.Fatalf("got %v, want error containing %q", err, c.Error)
			}
			if !reflect.DeepEqual(edges, beforeEdges) || !reflect.DeepEqual(forest, beforeForest) {
				t.Fatal("validator mutated input")
			}
		})
	}
}

func TestBothAlgorithmsValidatedOnSharedMSTCases(t *testing.T) {
	raw, err := os.ReadFile("../../fixtures/mst.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string
		N      int
		Edges  [][3]int64
		Weight int64
		Count  int
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	algorithms := []struct {
		name string
		run  func(int, []Edge) ([]Edge, error)
	}{{"Kruskal", Kruskal}, {"Prim", Prim}}
	for _, c := range cases {
		for _, algorithm := range algorithms {
			t.Run(c.Name+"/"+algorithm.name, func(t *testing.T) {
				edges := validationEdges(c.Edges)
				forest, err := algorithm.run(c.N, edges)
				if err != nil {
					t.Fatal(err)
				}
				if err := ValidateForest(c.N, edges, forest); err != nil {
					t.Fatal(err)
				}
				var weight int64
				for _, e := range forest {
					weight += e.Weight
				}
				if len(forest) != c.Count || weight != c.Weight {
					t.Fatalf("got count %d weight %d; want %d, %d", len(forest), weight, c.Count, c.Weight)
				}
			})
		}
	}
}

func TestForestValidationDeepChain(t *testing.T) {
	const n = 5000
	edges, reversed := make([]Edge, 0, n-1), make([]Edge, 0, n-1)
	for i := 0; i < n-1; i++ {
		edges = append(edges, Edge{i, i + 1, -int64(i)})
		reversed = append(reversed, Edge{i + 1, i, -int64(i)})
	}
	if err := ValidateForest(n, edges, reversed); err != nil {
		t.Fatal(err)
	}
}

// Also exercise the benchmark inputs in normal CI without timing benchmarks.
func TestMatchedMSTBenchmarkWorkloads(t *testing.T) {
	for _, n := range []int{64, 128, 256} {
		for _, dense := range []bool{false, true} {
			edges := benchmarkMSTGraph(n, dense)
			a, err := Kruskal(n, edges)
			if err != nil {
				t.Fatal(err)
			}
			b, err := Prim(n, edges)
			if err != nil {
				t.Fatal(err)
			}
			if err := ValidateForest(n, edges, a); err != nil {
				t.Fatalf("Kruskal n=%d dense=%t: %v", n, dense, err)
			}
			if err := ValidateForest(n, edges, b); err != nil {
				t.Fatalf("Prim n=%d dense=%t: %v", n, dense, err)
			}
			if len(a) != n-1 || len(b) != n-1 || benchmarkMSTWeight(a) != benchmarkMSTWeight(b) {
				t.Fatalf("forest mismatch n=%d dense=%t", n, dense)
			}
		}
	}
}
