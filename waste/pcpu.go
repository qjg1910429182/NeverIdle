package waste

import (
	"log"
	"math/rand"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/layou233/neveridle/controller"

	"github.com/shirou/gopsutil/v3/cpu"
	"golang.org/x/crypto/chacha20"
)

func CPUPercent(referencePercent float64) {
	maxStep := 100000.0
	rateImpact := maxStep / 1000
	controller.RunPID(newMachine(maxStep), referencePercent, rateImpact, false)
}

type machine struct {
	runtimePeriod   time.Duration // ms
	maxControlValue float64
	busyTime        atomic.Int64
	idleTime        atomic.Int64

	revolution float64
}

func newMachine(maxStep float64) *machine {
	e := &machine{runtimePeriod: time.Second, maxControlValue: maxStep}
	e.busyTime.Store(0)
	e.idleTime.Store(int64(time.Second))
	for i := 0; i < runtime.NumCPU(); i++ {
		go e.Run()
	}
	return e
}

func (m *machine) Run() {
	buffer := make([]byte, 4*MiB)
	_, _ = rand.Read(buffer)
	cipher, _ := chacha20.NewUnauthenticatedCipher(buffer[:32], buffer[:24])
	for {
		startTime := time.Now().UnixNano()
		for time.Now().UnixNano()-startTime < m.busyTime.Load() {
			cipher.XORKeyStream(buffer, buffer)
			newCipher, err := chacha20.NewUnauthenticatedCipher(buffer[:32], buffer[:24])
			if err == nil {
				cipher = newCipher
			}
		}
		time.Sleep(time.Duration(m.idleTime.Load()))
	}
}

func (m *machine) Measure() float64 {
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		log.Fatalln(err)
		return -1
	}
	return percent[0]
}

func (m *machine) Control(value float64) {
	// value range [0, maxControlValue] (unit: Nanosecond)
	m.revolution += value
	if m.revolution < 0 {
		m.revolution = 0
	} else if m.revolution > m.maxControlValue {
		m.revolution = m.maxControlValue
	}
	value = m.revolution / m.maxControlValue
	totalTime := m.runtimePeriod.Nanoseconds()
	busy := int64(float64(totalTime) * value)
	m.busyTime.Store(busy)
	m.idleTime.Store(totalTime - busy)
}
