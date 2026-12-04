'use strict';

const API = {
  weather: '/api/v1/weather',
  news: '/api/v1/news',
};

const NEWS_PAGE_SIZE = 15;
let allNews = [];
let visibleNews = 0;

const $ = (id) => document.getElementById(id);

async function getJSON(url) {
  const response = await fetch(url, {
    method: 'GET',
    headers: { Accept: 'application/json' },
    cache: 'no-store',
  });

  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`);
  }

  return response.json();
}

function safeExternalURL(value) {
  if (typeof value !== 'string' || value.trim() === '') return null;

  try {
    const parsed = new URL(value);
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return null;
    return parsed.href;
  } catch {
    return null;
  }
}

function formatNumber(value, digits = 0) {
  const number = Number(value);
  if (!Number.isFinite(number)) return '—';
  return new Intl.NumberFormat('ru-RU', {
    maximumFractionDigits: digits,
    minimumFractionDigits: digits,
  }).format(number);
}

function weatherInfo(code, isDay = 1) {
  const n = Number(code);
  if (n === 0) return { label: 'Ясно', icon: isDay ? '☀️' : '🌙', theme: isDay ? 'wx-clear-day' : 'wx-clear-night' };
  if (n === 1) return { label: 'Преимущественно ясно', icon: isDay ? '🌤️' : '🌙', theme: isDay ? 'wx-clear-day' : 'wx-clear-night' };
  if (n === 2) return { label: 'Переменная облачность', icon: '⛅', theme: 'wx-cloudy' };
  if (n === 3) return { label: 'Пасмурно', icon: '☁️', theme: 'wx-cloudy' };
  if (n === 45 || n === 48) return { label: 'Туман', icon: '🌫️', theme: 'wx-fog' };
  if ([51, 53, 55, 56, 57].includes(n)) return { label: 'Морось', icon: '🌦️', theme: 'wx-rain' };
  if ([61, 63, 65, 66, 67, 80, 81, 82].includes(n)) return { label: 'Дождь', icon: '🌧️', theme: 'wx-rain' };
  if ([71, 73, 75, 77, 85, 86].includes(n)) return { label: 'Снег', icon: '❄️', theme: 'wx-snow' };
  if ([95, 96, 99].includes(n)) return { label: 'Гроза', icon: '⛈️', theme: 'wx-storm' };
  return { label: 'Погодные условия', icon: '🌡️', theme: 'wx-cloudy' };
}

function renderWeather(data) {
  const location = data.location || data.Location || {};
  const current = data.current || data.Current || {};
  const city = [location.city ?? location.City, location.country ?? location.Country].filter(Boolean).join(', ');
  const weatherCode = current.weather_code ?? current.WeatherCode;
  const isDay = Number(current.is_day ?? current.IsDay ?? 1) === 1;
  const condition = weatherInfo(weatherCode, isDay);

  $('weather-location').textContent = city || 'Местоположение';
  $('weather-icon').textContent = condition.icon;
  $('current-temperature').textContent = `${formatNumber(current.temperature ?? current.Temperature, 0)}°`;
  $('current-condition').textContent = condition.label;
  $('current-feels').textContent = `Ощущается как ${formatNumber(current.feels_like ?? current.FeelsLike, 0)}°`;
  $('humidity-value').textContent = `${formatNumber(current.humidity ?? current.Humidity)}%`;
  $('wind-value').textContent = `${formatNumber(current.wind_speed ?? current.WindSpeed, 1)} км/ч`;
  $('precipitation-value').textContent = `${formatNumber(current.precipitation ?? current.Precipitation, 1)} мм`;

  const widget = $('weather-widget');
  widget.classList.remove('wx-loading', 'wx-clear-day', 'wx-clear-night', 'wx-cloudy', 'wx-rain', 'wx-snow', 'wx-storm', 'wx-fog');
  widget.classList.add(condition.theme);

  const forecastData = data.forecast ?? data.Forecast;
  const forecasts = Array.isArray(forecastData) ? forecastData : [];
  const list = $('forecast-list');
  list.replaceChildren();

  if (forecasts.length === 0) {
    const message = document.createElement('p');
    message.className = 'widget-error';
    message.textContent = 'Прогноз пока недоступен.';
    list.append(message);
    return;
  }

  forecasts.slice(0, 7).forEach((day, index) => {
    const code = day.weather_code ?? day.WeatherCode;
    const info = weatherInfo(code, 1);
    const row = document.createElement('div');
    row.className = 'forecast-row';

    const dateValue = day.date ?? day.Date;
    const date = formatForecastDate(dateValue, index);
    const dayLabel = document.createElement('span');
    dayLabel.className = 'forecast-day';
    dayLabel.textContent = date;

    const icon = document.createElement('span');
    icon.className = 'forecast-icon';
    icon.textContent = info.icon;
    icon.title = info.label;

    const rain = document.createElement('span');
    rain.className = 'forecast-rain';
    const rainValue = day.precipitation_probability ?? day.PrecipitationProbability;
    rain.textContent = rainValue == null ? '' : `💧 ${formatNumber(rainValue)}%`;
    rain.title = 'Вероятность осадков';

    const temps = document.createElement('span');
    temps.className = 'forecast-temps';
    const max = day.temperature_max ?? day.TemperatureMax;
    const min = day.temperature_min ?? day.TemperatureMin;
    const high = document.createElement('strong');
    high.textContent = `${formatNumber(max, 0)}°`;
    const low = document.createElement('span');
    low.textContent = `${formatNumber(min, 0)}°`;
    temps.append(high, low);

    row.append(dayLabel, icon, rain, temps);
    list.append(row);
  });
}

function formatForecastDate(value, index) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}/.test(value)) {
    return index === 0 ? 'Сегодня' : `День ${index + 1}`;
  }

  const [year, month, day] = value.slice(0, 10).split('-').map(Number);
  const date = new Date(year, month - 1, day);
  if (index === 0) return 'Сегодня';
  if (index === 1) return 'Завтра';
  return new Intl.DateTimeFormat('ru-RU', { weekday: 'short', day: 'numeric' }).format(date).replace('.', '');
}

function formatAge(unixSeconds) {
  const timestamp = Number(unixSeconds) * 1000;
  if (!Number.isFinite(timestamp) || timestamp <= 0) return 'время неизвестно';

  const minutes = Math.max(0, Math.floor((Date.now() - timestamp) / 60000));
  if (minutes < 1) return 'только что';
  if (minutes < 60) return `${minutes} мин. назад`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} ч. назад`;
  const days = Math.floor(hours / 24);
  if (days < 7) return `${days} дн. назад`;

  return new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short' }).format(new Date(timestamp));
}

function getCommentCount(item) {
  // Correct field is `descendants`. Accept the current typo while backend is being corrected.
  const total = Number(item.descendants ?? item.descendatns ?? 0);
  if (Number.isFinite(total) && total > 0) {
    return { value: total, approximate: false };
  }

  // `kids` contains direct child IDs; it is a useful temporary fallback, but not the full thread count.
  const directReplies = Array.isArray(item.kids) ? item.kids.length : 0;
  return { value: directReplies, approximate: directReplies > 0 };
}

function normalizeNews(payload) {
  const rows = Array.isArray(payload)
    ? payload
    : Array.isArray(payload?.items)
      ? payload.items
      : Array.isArray(payload?.news)
        ? payload.news
        : [];

  // Current backend response contains zero-value placeholders before the real records.
  return rows.filter((item) => item && Number(item.id) > 0 && typeof item.title === 'string' && item.title.trim() !== '');
}

function createMetaChip(text, className = '') {
  const chip = document.createElement('span');
  chip.className = `meta-chip ${className}`.trim();
  chip.textContent = text;
  return chip;
}

function createNewsItem(item, index) {
  const article = document.createElement('article');
  article.className = 'news-item';

  const rank = document.createElement('div');
  rank.className = 'news-rank';
  rank.textContent = String(index + 1).padStart(2, '0');

  const content = document.createElement('div');
  content.className = 'news-content';

  const discussionURL = `https://news.ycombinator.com/item?id=${encodeURIComponent(item.id)}`;
  const externalURL = safeExternalURL(item.url);
  const titleLink = document.createElement('a');
  titleLink.className = 'news-title';
  titleLink.href = externalURL || discussionURL;
  titleLink.target = '_blank';
  titleLink.rel = 'noopener noreferrer';
  titleLink.textContent = item.title;
  content.append(titleLink);

  if (externalURL) {
    try {
      const domain = new URL(externalURL).hostname.replace(/^www\./, '');
      const domainLabel = document.createElement('span');
      domainLabel.className = 'news-domain';
      domainLabel.textContent = domain;
      content.append(domainLabel);
    } catch { /* The URL has already been validated. */ }
  }

  const meta = document.createElement('div');
  meta.className = 'news-meta';
  meta.append(createMetaChip(`↑ ${formatNumber(item.score)}`, 'score'));
  meta.append(createMetaChip(`by ${item.by || 'unknown'}`));
  meta.append(createMetaChip(formatAge(item.time)));

  const comments = getCommentCount(item);
  const commentsLink = document.createElement('a');
  commentsLink.className = 'meta-chip discuss-link';
  commentsLink.href = discussionURL;
  commentsLink.target = '_blank';
  commentsLink.rel = 'noopener noreferrer';
  commentsLink.textContent = `↗ ${formatNumber(comments.value)} ${comments.approximate ? 'ответов' : 'комментариев'}`;
  commentsLink.title = comments.approximate
    ? 'Временная оценка: количество прямых ответов (kids), не вся ветка обсуждения'
    : 'Количество комментариев в обсуждении';
  meta.append(commentsLink);

  const type = document.createElement('span');
  type.className = 'story-type';
  type.textContent = item.type || 'story';
  meta.append(type);

  content.append(meta);
  article.append(rank, content);
  return article;
}

function renderNews() {
  const list = $('news-list');
  list.replaceChildren();

  const end = Math.min(visibleNews, allNews.length);
  const fragment = document.createDocumentFragment();
  allNews.slice(0, end).forEach((item, index) => fragment.append(createNewsItem(item, index)));
  list.append(fragment);

  $('news-count').textContent = allNews.length
    ? `${formatNumber(allNews.length)} публикаций получено`
    : 'Публикаций нет';
  $('load-more').hidden = end >= allNews.length;
  $('news-error').hidden = true;
  list.setAttribute('aria-busy', 'false');
}

async function loadWeather() {
  $('weather-error').hidden = true;
  $('retry-weather').hidden = true;
  try {
    const data = await getJSON(API.weather);
    renderWeather(data);
  } catch (error) {
    $('weather-error').textContent = `Не удалось получить погоду (${error.message}).`;
    $('weather-error').hidden = false;
    $('retry-weather').hidden = false;
    $('weather-location').textContent = 'Данные недоступны';
  }
}

async function loadNews() {
  $('news-error').hidden = true;
  $('news-list').setAttribute('aria-busy', 'true');
  $('news-list').innerHTML = '<div class="news-skeleton"></div><div class="news-skeleton"></div><div class="news-skeleton"></div><div class="news-skeleton"></div>';

  try {
    const payload = await getJSON(API.news);
    allNews = normalizeNews(payload);
    visibleNews = Math.min(NEWS_PAGE_SIZE, allNews.length);
    renderNews();
  } catch (error) {
    $('news-list').replaceChildren();
    $('news-list').setAttribute('aria-busy', 'false');
    $('news-count').textContent = 'Нет данных';
    $('news-error').hidden = false;
    $('load-more').hidden = true;
  }
}

async function refreshAll() {
  const button = $('refresh-all');
  button.disabled = true;
  button.classList.add('is-loading');
  await Promise.allSettled([loadWeather(), loadNews()]);
  $('last-updated').textContent = `Обновлено: ${new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit' }).format(new Date())}`;
  button.disabled = false;
  button.classList.remove('is-loading');
}

$('refresh-all').addEventListener('click', refreshAll);
$('refresh-news').addEventListener('click', loadNews);
$('retry-news').addEventListener('click', loadNews);
$('retry-weather').addEventListener('click', loadWeather);
$('load-more').addEventListener('click', () => {
  visibleNews = Math.min(visibleNews + NEWS_PAGE_SIZE, allNews.length);
  renderNews();
});

refreshAll();
