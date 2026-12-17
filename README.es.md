# ARA 1020 — Monitor de Calidad del Aire

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Medidores por estación para PM2.5, PM10, ozono y NO2 — con alertas honestas.

## Qué hace
Calcula un ICA por estación a partir de PM2.5, PM10, O3 y NO2 (rangos simplificados estilo EPA), nombra el contaminante dominante, clasifica cada estación y emite alertas desde ICA 101.

## Ejemplo (demo)
```bash
./bin/ara1020 demo
./bin/ara1020 monitor exemplo/stations.json
```
```text
{
  "date": "2026-12-17",
  "stations": [
    {
      "name": "Hillcrest",
      "aqi": 158,
      "category": "Unhealthy",
      "dominant": "O3",
      "pm25": 9.4,
      "pm10": 21,
      "o3": 88,
      "no2": 17
    },
    {
      "name": "Portside",
      "aqi": 158,
      "category": "Unhealthy",
      "dominant": "PM2.5",
      "pm25": 71,
      "pm10": 132,
      "o3": 55,
      "no2": 64
    },
    {
      "name": "Downtown",
      "aqi": 130,
      "category": "Unhealthy for sensitive groups",
      "dominant": "PM2.5",
      "pm25": 47.5,
      "pm10": 88,
      "o3": 74,
      "no2": 92
    },
    {
      "name": "Riverside",
      "aqi": 72,
      "category": "Moderate",
      "dominant": "O3",
      "pm25": 18.2,
      "pm10": 42,
      "o3": 61,
      "no2": 38
    }
  ],
  "alerts": [
    "Downtown AQI 130 (Unhealthy for sensitive groups, dominant PM2.5)",
    "Hillcrest AQI 158 (Unhealthy, dominant O3)",
    "Portside AQI 158 (Unhealthy, dominant PM2.5)"
  ],
  "worst_station": "Hillcrest",
  "average_aqi": 129.5
}
```

![Captura de la interfaz](assets/print.png)

## Gráfico generado por el propio código
![grafico](assets/grafico.svg)

## Cómo ejecutar
```bash
./bin/ara1020 serve   # http://127.0.0.1:10200
./bin/ara1020 --version
make check
```
Go, standard library only, zero dependencies. Interface in English, Portuguese and Spanish (selector, saved preference, English by default).

## API
- `GET /api/health` → `{"ok":true,"agente":"ara1020","porta":10200}`
- `GET /api/demo`
- `POST /api/monitor` with the JSON shape of `exemplo/stations.json`

## Pruebas
```bash
make test
make check   # tests + deterministic grafico.svg diff + demo + example
```

## Privacidad
Local and private: binds only `127.0.0.1:10200`, no external network, no CDN, no telemetry.

## Límites honestos
Límites honestos: estimaciones educativas y locales a partir de los datos que usted aporta. No reemplaza a organismos oficiales de calidad del aire, orientación médica ni de emergencia. Los datos de la demo son ficticios y fijos (2026-12-17). Nada sale de su máquina.

## Licencia
MIT © 2026 allyxzs
