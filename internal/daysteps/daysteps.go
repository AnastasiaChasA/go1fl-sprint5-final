package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 2 {
		return fmt.Errorf("incorrect data %s", datastring)
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return fmt.Errorf("incorrect steps %s", dataSplit[0])
	}
	if steps <= 0 {
		return fmt.Errorf("incorrect steps %d", steps)
	}
	ds.Steps = steps
	duration, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		return fmt.Errorf("incorrect duration %s", dataSplit[1])
	}
	if duration <= time.Duration(0) {
		return fmt.Errorf("incorrect duration %v", duration)
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
