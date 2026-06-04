package weather

import (
	"fmt"
	"time"

	"github.com/fatih/color"
)

func Display(w *Weather) {

	location, current, hours := w.Location, w.Current, w.Forecast.Forecastday[0].Hour

	fmt.Printf("%s, %s: %.1fC, %s\n", location.Name, location.Country, current.TempC, current.Condition.Text)

	for _, hour := range hours {

		date := time.Unix(hour.TimeEpoch, 0)

		if date.Before(time.Now()) {
			continue
		}

		message := fmt.Sprintf(
			"%s - %.0fC, %0.f%%, %s\n",
			date.Format("15:04"),
			hour.TimeC,
			hour.ChanceOfRain,
			hour.Condition.Text,
		)

		if hour.ChanceOfRain == 0 {
			color.Green(message)
		} else if hour.ChanceOfRain < 40 {
			fmt.Print(message)
		} else {
			color.Red(message)
		}
	}

}
