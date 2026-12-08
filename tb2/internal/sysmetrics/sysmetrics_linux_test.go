package sysmetrics

import (
	"strconv"
	"syscall"
	"testing"
	"time"
)

// cpuSegundosKernel devuelve el CPU (usuario+sistema) del proceso según
// getrusage, una fuente independiente de /proc/self/stat.
func cpuSegundosKernel(t *testing.T) float64 {
	t.Helper()
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		t.Fatalf("getrusage: %v", err)
	}
	tv := func(v syscall.Timeval) float64 { return float64(v.Sec) + float64(v.Usec)/1e6 }
	return tv(ru.Utime) + tv(ru.Stime)
}

// TestSamplerMeasuresBusyLoop comprueba que el muestreador detecta carga real.
//
// En un runner de CI compartido (pocos núcleos, CPU limitada, vecino ruidoso,
// -race) el bucle ocupado no recibe el 100 % de un núcleo, así que "cerca de
// 100 %" no es una propiedad del muestreador sino del planificador. Por eso se
// verifican dos cosas que sí dependen del muestreador:
//  1. Detecta carga: el valor supera claramente el de un proceso en reposo.
//  2. Es fiel: coincide con el CPU realmente consumido según getrusage en la
//     misma ventana, sea cual sea la fracción de núcleo que dio el planificador.
//
// La medición se reintenta de forma acotada porque un solo evento de
// planificación puede arruinar una ventana corta.
func TestSamplerMeasuresBusyLoop(t *testing.T) {
	const (
		intentos  = 3
		ventana   = 500 * time.Millisecond
		minimoPct = 10.0 // muy por encima del reposo (~0 %) y por debajo de lo que da un runner estrangulado
		tolAbs    = 20.0 // puntos porcentuales de diferencia con getrusage
	)
	var ultimo string
	for i := 1; i <= intentos; i++ {
		var s Sampler
		s.Sample()
		cpu0, t0 := cpuSegundosKernel(t), time.Now()
		end := t0.Add(ventana)
		x := 0
		for time.Now().Before(end) { // ~1 núcleo ocupado
			x++
		}
		cpu1, t1 := cpuSegundosKernel(t), time.Now()
		cpu, rss, ok := s.Sample()
		if !ok || rss <= 0 {
			t.Fatalf("lectura no disponible: cpu=%.1f rss=%.1f ok=%v", cpu, rss, ok)
		}
		esperado := 100 * (cpu1 - cpu0) / t1.Sub(t0).Seconds()
		dif := cpu - esperado
		if dif < 0 {
			dif = -dif
		}
		if cpu >= minimoPct && dif <= tolAbs {
			t.Logf("intento %d: CPU %.1f%% (getrusage %.1f%%), RSS %.1f MB (x=%d)", i, cpu, esperado, rss, x)
			return
		}
		ultimo = "CPU medido=" + fmtPct(cpu) + "% getrusage=" + fmtPct(esperado) + "% (mínimo " + fmtPct(minimoPct) + "%, tolerancia ±" + fmtPct(tolAbs) + " pts)"
		t.Logf("intento %d/%d descartado: %s", i, intentos, ultimo)
	}
	t.Fatalf("el muestreador no reflejó la carga tras %d intentos: %s", intentos, ultimo)
}

func fmtPct(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
