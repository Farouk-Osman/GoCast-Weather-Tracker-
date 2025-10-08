const btn = document.getElementById('btn');
const cityInput = document.getElementById('city');
const result = document.getElementById('result');
const raw = document.getElementById('raw');
const toggleBtn = document.getElementById('toggleBtn');
const jsonContainer = document.getElementById('jsonContainer');

async function fetchWeather() {
  const city = cityInput.value.trim();
  
  btn.disabled = true;
  btn.classList.add('loading');
  result.innerHTML = '';
  raw.textContent = '(loading...)';
  
  try {
    const q = city ? ('?city=' + encodeURIComponent(city)) : '';
    const res = await fetch('/weather' + q);
    
    if (!res.ok) {
      const text = await res.text();
      result.innerHTML = '<div class="error-message">Error: ' + res.status + ' ' + res.statusText + '<br>' + text + '</div>';
      raw.textContent = text;
      return;
    }
    
    const data = await res.json();
    raw.textContent = JSON.stringify(data, null, 2);
    
    const temp = Math.round(data.main?.temp ?? 0);
    const pressure = data.main?.pressure ?? 'N/A';
    const humidity = data.main?.humidity ?? 'N/A';
    const name = data.name || 'Unknown';
    const desc = (data.weather && data.weather[0] && data.weather[0].description) ? data.weather[0].description : 'N/A';
    const icon = (data.weather && data.weather[0] && data.weather[0].icon) ? data.weather[0].icon : '';
    const iconUrl = icon ? ('https://openweathermap.org/img/wn/' + icon + '@2x.png') : '';

    result.innerHTML = `
      <div class="weather-card">
        <div class="weather-header">
          ${iconUrl ? `<img src="${iconUrl}" alt="weather icon" class="weather-icon">` : ''}
          <div class="weather-info">
            <h2>${name}</h2>
            <div class="description">${desc}</div>
          </div>
        </div>
        <div class="weather-metrics">
          <div class="metric">
            <div class="metric-label">Temperature</div>
            <div class="metric-value">${temp}°C</div>
          </div>
          <div class="metric">
            <div class="metric-label">Pressure</div>
            <div class="metric-value">${pressure} hPa</div>
          </div>
          <div class="metric">
            <div class="metric-label">Humidity</div>
            <div class="metric-value">${humidity}%</div>
          </div>
        </div>
      </div>
    `;
  } catch (err) {
    result.innerHTML = '<div class="error-message">Network error: ' + err.message + '</div>';
    raw.textContent = err.toString();
  } finally {
    btn.disabled = false;
    btn.classList.remove('loading');
  }
}

function toggleDetails() {
  toggleBtn.classList.toggle('active');
  jsonContainer.classList.toggle('show');
}

btn.addEventListener('click', fetchWeather);
toggleBtn.addEventListener('click', toggleDetails);
cityInput.addEventListener('keydown', (e) => { 
  if (e.key === 'Enter') fetchWeather(); 
});

cityInput.value = 'Cairo';
fetchWeather();
