package audio

import (
	"math"
	"sync"
	"testing"
	"time"

	signal "github.com/robertpelloni/omniaudio/signal"
)

func TestBiquadFilter_Name(t *testing.T) {
	f := NewBiquadFilter()
	if f.Name() != "OmniFilter" {
		t.Errorf("expected OmniFilter, got %s", f.Name())
	}
}

func TestBiquadFilter_Process(t *testing.T) {
	// Initialize UI EventLoop to handle signals gracefully during SetLowPass
	el := signal.GetEventLoop()
	go el.Run()
	defer el.Stop()

	f := NewBiquadFilter()
	f.SetLowPass(44100.0, 1000.0, 0.707)

	buffer := make([]float32, 256)
	for i := range buffer {
		buffer[i] = 1.0
	}

	f.Process(buffer)

	if buffer[0] == 1.0 {
		t.Errorf("expected buffer to be modified by filter, but got original value")
	}
}

func TestBiquadFilter_SignalEmission(t *testing.T) {
	el := signal.GetEventLoop()
	go el.Run()
	defer el.Stop()

	f := NewBiquadFilter()

	var wg sync.WaitGroup
	wg.Add(3)

	var emittedType int
	var emittedCutoff float64
	var emittedResonance float64

	f.TypeChanged.Connect(func(args ...interface{}) {
		defer wg.Done()
		if len(args) > 0 {
			if v, ok := args[0].(int); ok {
				emittedType = v
			}
		}
	})

	f.CutoffChanged.Connect(func(args ...interface{}) {
		defer wg.Done()
		if len(args) > 0 {
			if v, ok := args[0].(float64); ok {
				emittedCutoff = v
			}
		}
	})

	f.ResonanceChanged.Connect(func(args ...interface{}) {
		defer wg.Done()
		if len(args) > 0 {
			if v, ok := args[0].(float64); ok {
				emittedResonance = v
			}
		}
	})

	f.SetType(HighPass)
	f.SetCutoff(5000.0)
	f.SetResonance(1.5)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if emittedType != int(HighPass) {
			t.Errorf("Expected TypeChanged %d, got %d", HighPass, emittedType)
		}
		if emittedCutoff != 5000.0 {
			t.Errorf("Expected CutoffChanged %f, got %f", 5000.0, emittedCutoff)
		}
		if emittedResonance != 1.5 {
			t.Errorf("Expected ResonanceChanged %f, got %f", 1.5, emittedResonance)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for filter signals via EventLoop")
	}
}

// The old suite only asserted buffer[0] != 1.0 after one Process, which held
// even when the filter was an input-feedback FIR with no b0 and setters never
// recomputed coefficients. These tests pin the real DSP behaviour.

func TestBiquadFilter_InitialStateFinite(t *testing.T) {
	f := NewBiquadFilter()
	buffer := make([]float32, 16)
	for i := range buffer {
		buffer[i] = 1.0
	}
	f.ProcessBlock(buffer)
	for i, v := range buffer {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			t.Fatalf("sample %d is %v: coefficients were not seeded before first Process", i, v)
		}
	}
}

func TestBiquadFilter_SetTypeRecomputesCoefficients(t *testing.T) {
	low := NewBiquadFilter()
	low.SetLowPass(44100.0, 1000.0, 0.707)

	high := NewBiquadFilter()
	high.SetLowPass(44100.0, 1000.0, 0.707)
	high.SetType(HighPass)

	// Identical input; if SetType does not recompute coefficients the two
	// outputs stay bit-identical forever.
	in := make([]float32, 64)
	for i := range in {
		in[i] = float32(math.Sin(2.0 * math.Pi * 100.0 * float64(i) / 44100.0))
	}
	a := append([]float32(nil), in...)
	b := append([]float32(nil), in...)
	low.ProcessBlock(a)
	high.ProcessBlock(b)

	diff := 0.0
	for i := range a {
		diff += math.Abs(float64(a[i] - b[i]))
	}
	if diff == 0 {
		t.Fatal("SetType(HighPass) produced identical output to LowPass: coefficients were not recomputed")
	}
}

func TestBiquadFilter_SetCutoffRecomputesCoefficients(t *testing.T) {
	wide := NewBiquadFilter()
	wide.SetLowPass(44100.0, 10000.0, 0.707)

	narrow := NewBiquadFilter()
	narrow.SetLowPass(44100.0, 10000.0, 0.707)
	narrow.SetCutoff(200.0)

	// 8 kHz tone: a 10 kHz lowpass passes it, a 200 Hz lowpass kills it.
	in := make([]float32, 128)
	for i := range in {
		in[i] = float32(math.Sin(2.0 * math.Pi * 8000.0 * float64(i) / 44100.0))
	}
	a := append([]float32(nil), in...)
	b := append([]float32(nil), in...)
	wide.ProcessBlock(a)
	narrow.ProcessBlock(b)

	var ea, eb float64
	for i := range in {
		ea += float64(a[i] * a[i])
		eb += float64(b[i] * b[i])
	}
	if ea <= eb {
		t.Fatalf("SetCutoff(200) did not attenuate an 8 kHz tone more than cutoff 10000 (energy %f vs %f)", eb, ea)
	}
}

func TestBiquadFilter_SetResonanceRecomputesCoefficients(t *testing.T) {
	lowQ := NewBiquadFilter()
	lowQ.SetLowPass(44100.0, 1000.0, 0.5)

	highQ := NewBiquadFilter()
	highQ.SetLowPass(44100.0, 1000.0, 0.5)
	highQ.SetResonance(8.0)

	in := make([]float32, 64)
	for i := range in {
		in[i] = float32(math.Sin(2.0 * math.Pi * 1000.0 * float64(i) / 44100.0))
	}
	a := append([]float32(nil), in...)
	b := append([]float32(nil), in...)
	lowQ.ProcessBlock(a)
	highQ.ProcessBlock(b)

	diff := 0.0
	for i := range a {
		diff += math.Abs(float64(a[i] - b[i]))
	}
	if diff == 0 {
		t.Fatal("SetResonance(8) produced identical output to Q=0.5: coefficients were not recomputed")
	}
}

func TestBiquadFilter_LowPassAttenuatesHighFrequency(t *testing.T) {
	f := NewBiquadFilter()
	f.SetLowPass(44100.0, 200.0, 0.707)

	// 10 kHz sine through a 200 Hz lowpass: steady-state output must be small.
	const n = 2048
	buffer := make([]float32, n)
	for i := range buffer {
		buffer[i] = float32(math.Sin(2.0 * math.Pi * 10000.0 * float64(i) / 44100.0))
	}
	f.ProcessBlock(buffer)

	// Ignore the first 512 samples (biquad transient), measure the tail.
	var energy float64
	for i := 512; i < n; i++ {
		energy += float64(buffer[i] * buffer[i])
	}
	rms := math.Sqrt(energy / float64(n-512))
	if rms > 0.05 {
		t.Errorf("200 Hz lowpass left RMS %f of a 10 kHz tone: filter is not attenuating", rms)
	}
}

func TestBiquadFilter_HighPassBlocksDC(t *testing.T) {
	f := NewBiquadFilter()
	f.SetLowPass(44100.0, 1000.0, 0.707)
	f.SetType(HighPass)

	const n = 2048
	buffer := make([]float32, n)
	for i := range buffer {
		buffer[i] = 1.0 // DC
	}
	f.ProcessBlock(buffer)

	// A highpass must settle toward 0 on DC.
	tail := float64(buffer[n-1])
	if math.Abs(tail) > 0.05 {
		t.Errorf("HighPass DC tail = %f, expected near 0 (coefficients not applied)", tail)
	}
}

func TestBiquadFilter_StatefulAcrossCalls(t *testing.T) {
	// A real biquad carries x/y delay state; splitting one buffer in two and
	// processing it as two calls must equal processing it as one call.
	f1 := NewBiquadFilter()
	f1.SetLowPass(44100.0, 1000.0, 0.707)

	f2 := NewBiquadFilter()
	f2.SetLowPass(44100.0, 1000.0, 0.707)

	in := make([]float32, 128)
	for i := range in {
		in[i] = float32(math.Sin(2.0 * math.Pi * 300.0 * float64(i) / 44100.0))
	}

	whole := append([]float32(nil), in...)
	f1.ProcessBlock(whole)

	split := append([]float32(nil), in...)
	f2.ProcessBlock(split[:64])
	f2.ProcessBlock(split[64:])

	for i := range whole {
		if math.Abs(float64(whole[i]-split[i])) > 1e-6 {
			t.Fatalf("sample %d: split ProcessBlock diverged (%f vs %f): filter is stateless or state is wrong", i, whole[i], split[i])
		}
	}
}
