package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect steps: %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("incorrect weight: %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("incorrect height: %.2f", height)
	}
	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("incorrect duration: %v", duration)
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	return (weight * meanSpeed * duration.Minutes() * walkingCaloriesCoefficient) / minInH, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect steps: %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("incorrect weight: %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("incorrect height: %.2f", height)
	}
	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("incorrect duration: %v", duration)
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	return (weight * meanSpeed * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= time.Duration(0) {
		return 0
	}
	distance := Distance(steps, height)
	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := stepLengthCoefficient * height
	return float64(steps) * stepLength / mInKm
}
