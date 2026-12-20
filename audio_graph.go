package audio

import (
	"fmt"
	signal "github.com/robertpelloni/omniaudio/signal"
	"sort"
	"sync"
)

// AudioNode defines the contract for all Go-native DSP components.
type AudioNode interface {
	Name() string
	Process(buffer []float32)
}

type AudioGraph struct {
	mu        sync.RWMutex
	nodes     map[string]AudioNode
	links     map[string][]string // SrcID -> DestIDs
	isRunning bool

	GraphChanged      *signal.Signal
	ProcessingStarted *signal.Signal
	ProcessingStopped *signal.Signal
}

var (
	graphInstance *AudioGraph
	graphOnce     sync.Once
)

func GetAudioGraph() *AudioGraph {
	graphOnce.Do(func() {
		graphInstance = &AudioGraph{
			nodes:             make(map[string]AudioNode),
			links:             make(map[string][]string),
			GraphChanged:      signal.NewSignal("GraphChanged"),
			ProcessingStarted: signal.NewSignal("ProcessingStarted"),
			ProcessingStopped: signal.NewSignal("ProcessingStopped"),
		}
	})
	return graphInstance
}

// AddNode injects a new DSP component into the Go audio engine.
func (ag *AudioGraph) AddNode(node AudioNode) {
	ag.mu.Lock()
	ag.nodes[node.Name()] = node
	ag.mu.Unlock()

	ag.GraphChanged.Emit()
}

// Connect records a processing-order edge from srcName to destName.
// ProcessBlock honours these edges (sources before destinations). Buffer
// routing between nodes is not implemented — every node sees the same
// buffer in sequence (see TODO.md).
func (ag *AudioGraph) Connect(srcName, destName string) error {
	ag.mu.Lock()

	if _, ok := ag.nodes[srcName]; !ok {
		ag.mu.Unlock()
		return fmt.Errorf("node %s not found", srcName)
	}
	if _, ok := ag.nodes[destName]; !ok {
		ag.mu.Unlock()
		return fmt.Errorf("node %s not found", destName)
	}

	ag.links[srcName] = append(ag.links[srcName], destName)
	ag.mu.Unlock()

	ag.GraphChanged.Emit()
	return nil
}

// processOrder returns node names in link-respecting order (Kahn's
// algorithm, ties broken by name) so Connect edges actually determine
// processing sequence. Nodes not reachable through links run last in name
// order. Caller must hold at least a read lock.
func (ag *AudioGraph) processOrder() []string {
	inDegree := make(map[string]int, len(ag.nodes))
	// Dedupe edges: Connect appends, so a repeated edge must not inflate
	// in-degree or the node never reaches zero and would be dropped.
	succ := make(map[string]map[string]bool, len(ag.nodes))
	for name := range ag.nodes {
		inDegree[name] = 0
		succ[name] = make(map[string]bool)
	}
	for src, dsts := range ag.links {
		if _, ok := ag.nodes[src]; !ok {
			continue
		}
		for _, d := range dsts {
			if _, ok := ag.nodes[d]; !ok {
				continue
			}
			if !succ[src][d] {
				succ[src][d] = true
				inDegree[d]++
			}
		}
	}

	ready := make([]string, 0, len(ag.nodes))
	for name, deg := range inDegree {
		if deg == 0 {
			ready = append(ready, name)
		}
	}
	sort.Strings(ready)

	order := make([]string, 0, len(ag.nodes))
	for len(ready) > 0 {
		name := ready[0]
		ready = ready[1:]
		order = append(order, name)

		next := make([]string, 0, len(succ[name]))
		for d := range succ[name] {
			next = append(next, d)
		}
		sort.Strings(next)
		for _, d := range next {
			inDegree[d]--
			if inDegree[d] == 0 {
				ready = append(ready, d)
			}
		}
		sort.Strings(ready)
	}

	// Cycle or orphan fallback: anything not emitted runs last, name order,
	// so no node is silently skipped.
	if len(order) < len(ag.nodes) {
		seen := make(map[string]bool, len(order))
		for _, n := range order {
			seen[n] = true
		}
		rest := make([]string, 0, len(ag.nodes)-len(order))
		for name := range ag.nodes {
			if !seen[name] {
				rest = append(rest, name)
			}
		}
		sort.Strings(rest)
		order = append(order, rest...)
	}
	return order
}

// ProcessBlock runs every node over the shared buffer in Connect order.
// Order is deterministic (topological, name-tied) so the same graph always
// produces the same output.
func (ag *AudioGraph) ProcessBlock(buffer []float32) {
	ag.mu.RLock()
	defer ag.mu.RUnlock()

	order := ag.processOrder()
	for _, name := range order {
		ag.nodes[name].Process(buffer)
	}
}

func (ag *AudioGraph) Start() {
	ag.mu.Lock()
	if ag.isRunning {
		ag.mu.Unlock()
		return
	}
	ag.isRunning = true
	ag.mu.Unlock()

	fmt.Println("AudioGraph: marked running (no device thread; Process is pull-based).")
	ag.ProcessingStarted.Emit()
}

func (ag *AudioGraph) Stop() {
	ag.mu.Lock()
	if !ag.isRunning {
		ag.mu.Unlock()
		return
	}
	ag.isRunning = false
	ag.mu.Unlock()

	fmt.Println("AudioGraph: marked stopped.")
	ag.ProcessingStopped.Emit()
}
