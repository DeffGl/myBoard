package mapper

import (
	"myBoard/model/in_api"
	"myBoard/model/out_api"
)

func ToForecast(results *out_api.CityInfo, weather *out_api.OpenMeteoResponse) in_api.WeatherResponse {
	weatherResponse := in_api.WeatherResponse{
		CurrentUnits: in_api.CurrentUnits{
			Time:                weather.CurrentUnits.Time,
			Interval:            weather.CurrentUnits.Interval,
			Temperature2M:       weather.CurrentUnits.Temperature2M,
			RelativeHumidity2M:  weather.CurrentUnits.RelativeHumidity2M,
			ApparentTemperature: weather.CurrentUnits.ApparentTemperature,
			Precipitation:       weather.CurrentUnits.Precipitation,
			WeatherCode:         weather.CurrentUnits.WeatherCode,
			WindSpeed10M:        weather.CurrentUnits.WindSpeed10M,
			IsDay:               weather.CurrentUnits.IsDay,
		},
		DailyUnits: in_api.DailyUnits{
			Time:                        weather.DailyUnits.Time,
			WeatherCode:                 weather.DailyUnits.WeatherCode,
			Temperature2MMax:            weather.DailyUnits.Temperature2MMax,
			Temperature2MMin:            weather.DailyUnits.Temperature2MMin,
			PrecipitationProbabilityMax: weather.DailyUnits.PrecipitationProbabilityMax,
			ApparentTemperatureMin:      weather.DailyUnits.ApparentTemperatureMin,
			ApparentTemperatureMax:      weather.DailyUnits.ApparentTemperatureMax,
			WindSpeed10MMax:             weather.DailyUnits.WindSpeed10MMax,
		},
		Location: in_api.Location{
			City:      results.Name,
			Country:   results.Country,
			Latitude:  results.Latitude,
			Longitude: results.Longitude,
			Timezone:  results.TimeZone,
		},
		Current: in_api.Current{
			Temperature:   weather.Current.Temperature2M,
			FeelsLike:     weather.Current.ApparentTemperature,
			Humidity:      weather.Current.RelativeHumidity2M,
			WindSpeed:     weather.Current.WindSpeed10M,
			Precipitation: weather.Current.Precipitation,
			WeatherCode:   weather.Current.WeatherCode,
			IsDay:         weather.Current.IsDay,
		},
	}

	forecast := make([]in_api.DailyForecast, len(weather.Daily.Time))

	for i := range forecast {
		forecast[i] = in_api.DailyForecast{
			Date:                     weather.Daily.Time[i],
			TemperatureMin:           weather.Daily.Temperature2MMin[i],
			TemperatureMax:           weather.Daily.Temperature2MMax[i],
			FeelsLikeMin:             weather.Daily.ApparentTemperatureMin[i],
			FeelsLikeMax:             weather.Daily.ApparentTemperatureMax[i],
			PrecipitationProbability: weather.Daily.PrecipitationProbabilityMax[i],
			WindSpeedMax:             weather.Daily.WindSpeed10MMax[i],
			WeatherCode:              weather.Daily.WeatherCode[i],
		}
	}

	weatherResponse.Forecast = forecast

	return weatherResponse
}


func ToNews(news *out_api.News) in_api.News{
	return in_api.News {
		By: news.By,
		Descendants: news.Descendants,
		Id: news.Id,
		Kids: news.Kids,
		Score: news.Score,
		Time: news.Time,
		Title: news.Title,
		Type: news.Type,
		Url: news.Url,
	}
}