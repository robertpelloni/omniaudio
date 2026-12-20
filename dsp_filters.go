package audio

import (
	"math"
	"sync"

	signal "github.com/robertpelloni/omniaudio/signal"
)

// FilterType matches the legacy C++ enum
type FilterType int

const (
	LowPass FilterType = iota
	HighPass
	BandPass
)

// BiquadFilter is a RBJ-cookbook biquad (Direct Form I) computed in Go.
// Coefficients are recomputed whenever type, cutoff, resonance, or sample rate
// change; ProcessBlock is a single-threaded stateful loop under mu.
type BiquadFilter struct {
	mu sync.Mutex
	// Normalized coefficients (divided by a0) so ProcessBlock avoids a per-sample divide.
	b0, b1, b2, a1, a2 float64
	// Direct Form I delay state: x[n-1], x[n-2], y[n-1], y[n-2].
	x1, x2, y1, y2 float64

	sampleRate float64
	filterType FilterType
	cutoff     float64
	resonance  float64

	TypeChanged      *signal.Signal
	CutoffChanged    *signal.Signal
	ResonanceChanged *signal.Signal
}

func NewBiquadFilter() *BiquadFilter {
	f := &BiquadFilter{
		sampleRate:       44100.0,
		filterType:       LowPass,
		cutoff:           2000.0,
		resonance:        0.707,
		TypeChanged:      signal.NewSignal("TypeChanged"),
		CutoffChanged:    signal.NewSignal("CutoffChanged"),
		ResonanceChanged: signal.NewSignal("ResonanceChanged"),
	}
	// Seed coefficients so Process is defined before any setter runs
	// (otherwise a0 would be 0 and the first Process would emit NaN).
	f.updateCoefficients()
	return f
}

// updateCoefficients recomputes the normalized RBJ biquad coefficients from
// the current filterType/cutoff/resonance/sampleRate. Caller must hold mu.
func (f *BiquadFilter) updateCoefficients() {
	fs := f.sampleRate
	if fs <= 0 {
		fs = 44100.0
	}
	// Keep cutoff strictly inside (0, Nyquist) and Q strictly positive so the
	// transform stays well-defined.
	cutoff := f.cutoff
	if cutoff <= 0 {
		cutoff = 1.0
	}
	nyquist := fs * 0.5
	if cutoff >= nyquist {
		cutoff = nyquist * 0.999
	}
	q := f.resonance
	if q <= 0 {
		q = 0.707
	}

	omega := 2.0 * math.Pi * cutoff / fs
	sn := math.Sin(omega)
	cs := math.Cos(omega)
	alpha := sn / (2.0 * q)

	var b0, b1, b2 float64
	switch f.filterType {
	case HighPass:
		b0 = (1.0 + cs) / 2.0
		b1 = -(1.0 + cs)
		b2 = (1.0 + cs) / 2.0
	case BandPass:
		// Constant 0 dB peak gain form.
		b0 = alpha
		b1 = 0.0
		b2 = -alpha
	default: // LowPass
		b0 = (1.0 - cs) / 2.0
		b1 = 1.0 - cs
		b2 = (1.0 - cs) / 2.0
	}

	a0 := 1.0 + alpha
	a1 := -2.0 * cs
	a2 := 1.0 - alpha

	inv := 1.0 / a0
	f.b0 = b0 * inv
	f.b1 = b1 * inv
	f.b2 = b2 * inv
	f.a1 = a1 * inv
	f.a2 = a2 * inv
}

// SetType changes the filter type, recomputes coefficients, and emits a signal.
func (f *BiquadFilter) SetType(t FilterType) {
	f.mu.Lock()
	changed := false
	if f.filterType != t {
		f.filterType = t
		f.updateCoefficients()
		changed = true
	}
	f.mu.Unlock()

	if changed {
		f.TypeChanged.Emit(int(t))
	}
}

// SetCutoff changes the cutoff frequency, recomputes coefficients, and emits a signal.
func (f *BiquadFilter) SetCutoff(c float64) {
	f.mu.Lock()
	changed := false
	if f.cutoff != c {
		f.cutoff = c
		f.updateCoefficients()
		changed = true
	}
	f.mu.Unlock()

	if changed {
		f.CutoffChanged.Emit(c)
	}
}

// SetResonance changes the resonance, recomputes coefficients, and emits a signal.
func (f *BiquadFilter) SetResonance(r float64) {
	f.mu.Lock()
	changed := false
	if f.resonance != r {
		f.resonance = r
		f.updateCoefficients()
		changed = true
	}
	f.mu.Unlock()

	if changed {
		f.ResonanceChanged.Emit(r)
	}
}

// SetLowPass sets sample rate, cutoff and Q, forces LowPass, recomputes
// coefficients, and emits the corresponding signals.
func (f *BiquadFilter) SetLowPass(sampleRate, cutoff, q float64) {
	f.mu.Lock()

	f.sampleRate = sampleRate
	f.cutoff = cutoff
	f.resonance = q
	f.filterType = LowPass
	f.updateCoefficients()

	f.mu.Unlock()

	f.TypeChanged.Emit(int(LowPass))
	f.CutoffChanged.Emit(cutoff)
	f.ResonanceChanged.Emit(q)
}

// ProcessBlock runs the biquad over a slice of PCM samples in place.
// Stateful across calls: each sample reads x[n-1..2] / y[n-1..2] from the
// previous sample, so order is significant and the loop is strictly sequential.
func (f *BiquadFilter) ProcessBlock(samples []float32) {
	f.mu.Lock()
	defer f.mu.Unlock()

	for i, s := range samples {
		in := float64(s)
		out := f.b0*in + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
		f.x2 = f.x1
		f.x1 = in
		f.y2 = f.y1
		f.y1 = out
		samples[i] = float32(out)
	}
}

// Name returns the node name for the AudioGraph.
func (f *BiquadFilter) Name() string {
	return "OmniFilter"
}

// Process conforms to the AudioNode interface.
func (f *BiquadFilter) Process(buffer []float32) {
	f.ProcessBlock(buffer)
}
