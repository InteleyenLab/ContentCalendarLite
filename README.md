# ContentCalendarLite

CLI Go para generar un calendario semanal de contenidos y exportarlo como CSV.

## Problema

Los equipos pequeños pierden tiempo armando desde cero una primera programación editorial.

## Implementación

- `calendar/calendar.go`: generador de siete entradas y exportador CSV.
- `cmd/calendar/main.go`: CLI con flags.
- `calendar/calendar_test.go`: prueba del calendario.
- Usa la librería estándar de Go, sin dependencias externas.

## Uso

```bash
go test ./...
go run ./cmd/calendar --brand Acme --channel LinkedIn --objective educate > calendar.csv
```

## Stack

Go 1.22 y librería estándar.

> Genera un punto de partida; la estrategia final necesita objetivos, audiencia y calendario comercial reales.