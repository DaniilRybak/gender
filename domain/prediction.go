package domain

import "time"

// Prediction представляет результат предсказания для одного примера
type Prediction struct {
	ID           string    `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	ActualSex    string    `json:"ground_truth"` // пусто если нет эталона
	PredictedSex string    `json:"predicted"`
	Confidence   float64   `json:"confidence"` // 0..1
	Meta         string    `json:"meta"`
	ImageURL     string    `json:"image_url,omitempty"`
}

// Metrics — агрегированные метрики по набору предсказаний
type Metrics struct {
	N                    int
	Correct              int
	Incorrect            int
	Accuracy             float64
	AvgConfidenceCorrect float64
	AvgConfidenceWrong   float64
	Confusion            map[string]map[string]int // Confusion[ground][pred] = count
}
