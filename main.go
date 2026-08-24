package main

import (
	"math"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Struktur Otak Neural Network (Perceptron Sederhana)
type NeuralNet struct {
	Weights [4]float64 // Bobot untuk 4 fitur input
	Bias    float64    // Titik keseimbangan AI
}

func initLogger() {
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "15:04:05.000",
	})
}

// Inisialisasi otak baru (lahir dari nol dengan bobot acak)
func loadTrainedBrain() NeuralNet {
	return NeuralNet{
		Weights: PreTrainedWeights,
		Bias:    PreTrainedBias,
	}
}
// Fungsi Aktivasi Sigmoid (Mengubah output matriks menjadi 0.0 - 1.0)
func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

// Sensor Ekstraksi Fitur (Mengubah Teks menjadi Matriks Angka)
func extractFeatures(domain string) [4]float64 {
	// X1: Deteksi keyword heuristik
	x1 := 0.0
	badWords := []string{"ads", "track", "sdk", "metric", "log", "telemetry"}
	for _, word := range badWords {
		if strings.Contains(domain, word) {
			x1 = 1.0
			break
		}
	}

	// X2: Kedalaman Subdomain (Hitung jumlah titik)
	x2 := float64(strings.Count(domain, "."))

	// X3: Panjang Domain (Normalisasi sederhana, dibagi 100)
	x3 := float64(len(domain)) / 100.0

	// X4: Entropy (Akan kita bangun algoritmanya nanti, sementara diset 0)
	x4 := 0.0 

	return [4]float64{x1, x2, x3, x4}
}

// Fase Prediksi AI (Maju / Forward Propagation)
func (nn *NeuralNet) Predict(domain string) float64 {
	inputs := extractFeatures(domain)
	sum := nn.Bias
	
	// Perhitungan Matriks: Sum(Input * Weight)
	for i := 0; i < 4; i++ {
		sum += inputs[i] * nn.Weights[i]
	}
	
	return sigmoid(sum)
}

func main() {
	initLogger()

	log.Info().Msg("🧠 Membangun Jaringan Saraf Tiruan dari Nol...")
	brain := loadTrainedBrain()

	log.Info().
		Float64("w1", brain.Weights[0]).
		Float64("w2", brain.Weights[1]).
		Float64("bias", brain.Bias).
		Msg("⚡ Otak berhasil diinisialisasi dengan sinapsis acak.")

	// Simulasi prediksi embrio AI
	testDomain := "ads.tiktok.com"
	threatLevel := brain.Predict(testDomain)
	
	log.Warn().
		Str("domain", testDomain).
		Float64("probabilitas_ancaman", threatLevel).
		Msg("🔬 Hasil Analisis AI Kustom")
}
