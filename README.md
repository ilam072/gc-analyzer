# GC Analyzer

**Описание:**
Программа на Go для анализа работы сборщика мусора и использования памяти в рантайме.
Отдаёт текущие метрики через HTTP-endpoint в формате, совместимом с Prometheus.
Поддерживает профилирование через `pprof`.
Позволяет динамически управлять частотой сборки мусора через HTTP.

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
| `go_gc_percent`            | Текущее значение GOGC (процент роста кучи до запуска следующего GC)                      |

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

| Эндпоинт        | Метод | Описание                                                             |
| --------------- | ----- | -------------------------------------------------------------------- |
| `/metrics`      | GET   | Возвращает метрики в формате Prometheus                              |
| `/gc`           | POST  | Изменяет значение GC percent (`debug.SetGCPercent`)                  |
| `/debug/pprof/` | GET   | Pprof интерфейс для профилирования CPU, памяти, горутин и блокировок |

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
# HELP go_gc_percent Current GC percentage (GOGC)
# TYPE go_gc_percent gauge
go_gc_percent 100
# HELP go_gc_last_pause_seconds Длительность последней паузы GC в секундах
# TYPE go_gc_last_pause_seconds gauge
go_gc_last_pause_seconds 0.000134
```

---

### Изменение частоты GC

Изменить значение GOGC (процент роста кучи до следующего GC):

```bash
curl -X POST "http://localhost:8080/gc?percent=50"
```

Ответ:

```
GC percent changed from 100 to 50
```

Проверить текущее значение:

```bash
curl http://localhost:8080/metrics | grep go_gc_percent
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
* `rest` — HTTP-хендлеры `/metrics` и `/gc`.
* `gc` — управление сборщиком мусора через `debug.SetGCPercent`.
* `types` — структура метрик `Metrics`.
* Pprof встроен через `_ "net/http/pprof"`.

---

## Настройка GC

Порог запуска GC управляется через `debug.SetGCPercent`.

По умолчанию используется значение `100`, что означает запуск GC при росте кучи на 100% от предыдущего объёма живых объектов.

Можно изменить значение динамически через HTTP-endpoint `/gc`.
