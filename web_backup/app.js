const API_URL = "/api/v1/weather";

const weatherDescriptions = {
  0: "Ясно",
  1: "Преимущественно ясно",
  2: "Переменная облачность",
  3: "Пасмурно",
  45: "Туман",
  48: "Изморозевый туман",
  51: "Лёгкая морось",
  53: "Морось",
  55: "Сильная морось",
  56: "Ледяная морось",
  57: "Сильная ледяная морось",
  61: "Небольшой дождь",
  63: "Дождь",
  65: "Сильный дождь",
  66: "Ледяной дождь",
  67: "Сильный ледяной дождь",
  71: "Небольшой снег",
  73: "Снегопад",
  75: "Сильный снегопад",
  77: "Снежные зёрна",
  80: "Небольшой ливень",
  81: "Ливень",
  82: "Сильный ливень",
  85: "Снегопад",
  86: "Сильный снегопад",
  95: "Гроза",
  96: "Гроза с градом",
  99: "Сильная гроза с градом",
};

const rainCodes = new Set([51, 53, 55, 56, 57, 61, 63, 65, 66, 67, 80, 81, 82]);
const snowCodes = new Set([71, 73, 75, 77, 85, 86]);
const fogCodes = new Set([45, 48]);
const stormCodes = new Set([95, 96, 99]);

const elements = {
  hero: document.querySelector("#weather-hero"),
  location: document.querySelector("#location-name"),
  temperature: document.querySelector("#current-temperature"),
  description: document.querySelector("#current-description"),
  feelsLike: document.querySelector("#feels-like"),
  icon: document.querySelector("#current-icon"),
  humidity: document.querySelector("#humidity"),
  windSpeed: document.querySelector("#wind-speed"),
  precipitation: document.querySelector("#precipitation"),
  forecast: document.querySelector("#forecast-list"),
  updatedAt: document.querySelector("#updated-at"),
  timezone: document.querySelector("#timezone-label"),
  error: document.querySelector("#error-message"),
  refresh: document.querySelector("#refresh-button"),
};

function numberOrNull(value) {
  if (value === null || value === undefined || value === "") return null;
  const number = Number(value);
  return Number.isFinite(number) ? number : null;
}

function formatNumber(value, digits = 0) {
  const number = numberOrNull(value);
  if (number === null) return "—";
  return new Intl.NumberFormat("ru-RU", {
    maximumFractionDigits: digits,
    minimumFractionDigits: digits,
  }).format(number);
}

function formatTemperature(value) {
  const number = numberOrNull(value);
  if (number === null) return "—°";
  return `${Math.round(number)}°`;
}

function getDescription(code) {
  const normalizedCode = numberOrNull(code);
  return weatherDescriptions[normalizedCode] ?? "Погодные условия";
}

function getWeatherIcon(code, isDay = true) {
  const normalizedCode = numberOrNull(code);
  if (normalizedCode === 0) return isDay ? "☀️" : "🌙";
  if (normalizedCode === 1) return isDay ? "🌤️" : "🌙";
  if (normalizedCode === 2) return isDay ? "⛅" : "☁️";
  if (normalizedCode === 3) return "☁️";
  if (fogCodes.has(normalizedCode)) return "🌫️";
  if (rainCodes.has(normalizedCode)) return "🌧️";
  if (snowCodes.has(normalizedCode)) return "🌨️";
  if (stormCodes.has(normalizedCode)) return "⛈️";
  return "☁️";
}

function getWeatherTheme(code, isDay) {
  const normalizedCode = numberOrNull(code);
  let condition = "cloudy";

  if (normalizedCode === 0 || normalizedCode === 1) condition = "clear";
  else if (fogCodes.has(normalizedCode)) condition = "fog";
  else if (rainCodes.has(normalizedCode)) condition = "rain";
  else if (snowCodes.has(normalizedCode)) condition = "snow";
  else if (stormCodes.has(normalizedCode)) condition = "storm";

  return `${condition}-${isDay ? "day" : "night"}`;
}

function isDaytime(value) {
  // If is_day has not been added to the backend yet, use the daytime theme.
  if (value === null || value === undefined) return true;
  return value === true || Number(value) === 1;
}

function formatDate(dateValue, index) {
  if (!dateValue) return `День ${index + 1}`;
  // Use noon to avoid a date shifting because of the browser's timezone.
  const date = new Date(`${dateValue}T12:00:00`);
  if (Number.isNaN(date.getTime())) return String(dateValue);
  if (index === 0) return "Сегодня";
  return new Intl.DateTimeFormat("ru-RU", { weekday: "short", day: "numeric", month: "short" })
    .format(date)
    .replace(" г.", "");
}

function renderCurrent(data) {
  const current = data.current ?? {};
  const location = data.location ?? {};
  const code = current.weather_code;
  const day = isDaytime(current.is_day);

  const locationParts = [location.city, location.country].filter(Boolean);
  elements.location.textContent = locationParts.length ? locationParts.join(", ") : "Местоположение не указано";
  elements.temperature.textContent = formatTemperature(current.temperature);
  elements.description.textContent = getDescription(code);
  elements.feelsLike.textContent = `Ощущается как ${formatTemperature(current.feels_like)}`;
  elements.icon.textContent = getWeatherIcon(code, day);
  elements.humidity.textContent = `${formatNumber(current.humidity)}%`;
  elements.windSpeed.textContent = `${formatNumber(current.wind_speed, 1)} км/ч`;
  elements.precipitation.textContent = `${formatNumber(current.precipitation, 1)} мм`;
  elements.hero.dataset.theme = getWeatherTheme(code, day);
  elements.timezone.textContent = location.timezone ? `Часовой пояс: ${location.timezone}` : "Локальное время города";
}

function renderForecast(days) {
  if (!Array.isArray(days) || days.length === 0) {
    elements.forecast.innerHTML = '<div class="loading-card">Прогноз пока недоступен.</div>';
    return;
  }

  elements.forecast.replaceChildren();
  days.forEach((day, index) => {
    // Date is accepted as a fallback for the current backend response;
    // the preferred JSON name is lowercase "date".
    const date = day.date ?? day.Date;
    const code = day.weather_code;
    const card = document.createElement("article");
    card.className = "forecast-card";

    const dayLabel = document.createElement("div");
    dayLabel.className = "forecast-day";
    dayLabel.textContent = formatDate(date, index);

    const icon = document.createElement("div");
    icon.className = "forecast-icon";
    icon.setAttribute("aria-hidden", "true");
    icon.textContent = getWeatherIcon(code, true);

    const condition = document.createElement("div");
    condition.className = "forecast-condition";
    condition.textContent = getDescription(code);

    const temperatures = document.createElement("div");
    temperatures.className = "forecast-temps";
    const max = document.createElement("span");
    max.textContent = formatTemperature(day.temperature_max);
    const min = document.createElement("span");
    min.className = "low";
    min.textContent = formatTemperature(day.temperature_min);
    temperatures.append(max, min);

    const rain = document.createElement("div");
    rain.className = "forecast-rain";
    const probability = numberOrNull(day.precipitation_probability);
    rain.textContent = probability === null ? "" : `💧 ${formatNumber(probability)}%`;

    card.append(dayLabel, icon, condition, temperatures, rain);
    elements.forecast.append(card);
  });
}

function showError(message) {
  elements.error.textContent = message;
  elements.error.hidden = false;
}

async function loadWeather() {
  elements.refresh.disabled = true;
  elements.error.hidden = true;

  try {
    const response = await fetch(API_URL, {
      method: "GET",
      headers: { Accept: "application/json" },
      cache: "no-store",
    });

    if (!response.ok) {
      throw new Error(`Сервер вернул HTTP ${response.status}`);
    }

    const data = await response.json();
    if (!data || typeof data !== "object" || !data.current) {
      throw new Error("Ответ API не содержит объект current");
    }

    renderCurrent(data);
    renderForecast(data.forecast);
    elements.updatedAt.textContent = `Обновлено: ${new Intl.DateTimeFormat("ru-RU", {
      hour: "2-digit", minute: "2-digit",
    }).format(new Date())}`;
  } catch (error) {
    console.error("Не удалось загрузить погоду:", error);
    showError(`Не удалось загрузить погоду. ${error.message}. Проверь, что Go-сервер запущен и доступен ${API_URL}.`);
    elements.forecast.innerHTML = '<div class="loading-card">Не удалось получить прогноз.</div>';
  } finally {
    elements.refresh.disabled = false;
  }
}

elements.refresh.addEventListener("click", loadWeather);
loadWeather();
