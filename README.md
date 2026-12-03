# ContentCalendarLite

CLI Python para generar un calendario semanal de contenidos y exportarlo como CSV.

## Problema

Los equipos pequeños pierden tiempo armando desde cero una primera programación editorial.

## Implementación

- `content_calendar/calendar.py`: generador de siete entradas.
- Salida CSV compatible con Excel, Sheets y herramientas de operación.
- `tests/test_calendar.py`: prueba del número y contenido de entradas.
- `index.html`: demo visual para usuarios no técnicos.

## Uso

```bash
pip install -e .
content-calendar --brand Acme --channel LinkedIn --objective educate > calendar.csv
pytest
```

## Stack

Python 3.11+, argparse y csv estándar.

> Genera un punto de partida; la estrategia final necesita objetivos, audiencia y calendario comercial reales.