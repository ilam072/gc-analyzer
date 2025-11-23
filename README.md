# GC Analyzer

**Описание:**
Программа на Go для анализа работы сборщика мусора и использования памяти в рантайме.
Отдаёт текущие метрики через HTTP-endpoint в формате, совместимом с Prometheus.
Поддерживает профилирование через `pprof`.

---

## Функциональность

Программа собирает и отдаёт следующие метрики:

| Метрика                    | Описание                                                                                 |
| -------------------------- | ---------------------------------------------------------------------------------------- |
| `go_mem_alloc_bytes`       | Текущее количество байт, выделенных и находящихся в использовании (живые объекты в куче) |
| `go_mem_total_alloc_bytes` | Общее количество выделенных байт с начала работы программы                               |
| `go_mem_sys_bytes`         | Память, запрошенная у операционной системы                                               |
| `go_mem_mallocs_total`     | Количество операций malloc                                                               |
| `go_mem_frees_total`       | Количество операций free                                                                 |
| `go_heap_alloc_bytes`      | Используемая память кучи                                                                 |
| `go_gc_last_time_seconds`  | Время последнего завершённого GC в секундах (Unix timestamp)                             |
| `go_gc_next_trigger_bytes` | Порог памяти, при достижении которого запустится следующий GC                            |
| `go_gc_last_pause_seconds` | Длительность последней паузы GC в секундах                                               |

Дополнительно доступно профилирование через pprof (`/debug/pprof/`).

---

## Установка

1. Клонируем репозиторий:

```bash
git clone https://github.com/ilam072/gc-analyzer.git
cd gc-analyzer
```

2. Собираем:

```bash
go build -o gc-analyzer ./cmd/gc-analyzer
```

---

## Запуск

```bash
./gc-analyzer
```

По умолчанию сервер слушает порт `8080`.

---

## Доступные эндпоинты

| Эндпоинт        | Описание                                                             |
| --------------- | -------------------------------------------------------------------- |
| `/metrics`      | Возвращает метрики в формате Prometheus                              |
| `/debug/pprof/` | Pprof интерфейс для профилирования CPU, памяти, горутин и блокировок |

---

### Пример запроса метрик

```bash
curl http://localhost:8080/metrics
```

Пример вывода:

```
# HELP go_mem_alloc_bytes Текущее количество байт, выделенных и находящихся в использовании
# TYPE go_mem_alloc_bytes gauge
go_mem_alloc_bytes 5123456
# HELP go_mem_total_alloc_bytes Общее количество выделенных байт с начала работы программы
# TYPE go_mem_total_alloc_bytes counter
go_mem_total_alloc_bytes 20345678
# HELP go_gc_last_pause_seconds Длительность последней паузы GC в секундах
# TYPE go_gc_last_pause_seconds gauge
go_gc_last_pause_seconds 0.000134
```

---

### Pprof профилирование

1. CPU профилирование на 30 секунд:

```bash
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30
```

2. Heap (куча):

```bash
go tool pprof http://localhost:8080/debug/pprof/heap
```

3. Goroutines:

```bash
go tool pprof http://localhost:8080/debug/pprof/goroutine
```

---

## Архитектура

* `runtime` — собирает метрики из `runtime.ReadMemStats()`.
* `service` — слой обёртки для получения метрик.
* `rest` — HTTP-хендлер `/metrics`.
* `types` — структура метрик `Metrics`.
* Pprof встроен через `_ "net/http/pprof"`.

---

## Настройка GC

Можно управлять порогом запуска GC через `debug.SetGCPercent`, если требуется изменить частоту сборок мусора.
