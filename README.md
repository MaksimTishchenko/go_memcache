# Go Memcache Loader

Это реализация многопоточного загрузчика данных в **memcached**, переписанная с Python на **Go** с использованием idiomatic concurrency и protobuf.

Проект создан в рамках курса **OTUS: Python Professional** для сравнения производительности и архитектурных подходов Python vs Go.

---

## 🚀 Возможности

- Чтение `.tsv` (или `.tsv.gz`) файлов с колонками: `dev_type, dev_id, lat, lon, apps`
- Параллельная обработка строк с помощью worker pool (`goroutines`, `channels`)
- Сериализация в Protobuf (структура `UserApps`)
- Отправка в Memcached с ключом `dev_type:dev_id`
- Подсчёт ошибок и переименование файла при низком error rate

---

---

## ⚙️ Установка и сборка

> Требуется: Go 1.21+, Memcached (локально на `127.0.0.1:11211`)

### Установка зависимостей и генерация protobuf:

```bash
go mod tidy
./scripts/generate_protobuf.sh
````

### Сборка:

```bash
make build
```

### Запуск:

```bash
make run
```

или:

```bash
go run ./cmd/loader --pattern="sample_data/*.tsv"
```

---

## 🧪 Dry run

```bash
go run ./cmd/loader --pattern="sample_data/*.tsv" --dry
```

Логирует, какие ключи были бы вставлены, без записи в memcached.

---

## 📊 Сравнение с Python

| Характеристика     | Python (ThreadPool) | Go (goroutines + channels) |
| ------------------ | ------------------- | -------------------------- |
| Стартовая скорость | \~0.9 сек           | \~0.2 сек                  |
| Простота кода      | ++                  | +                          |
| Контроль ошибок    | +                   | ++                         |
| Параллельность     | GIL ограничивает    | Полноценная                |
| Зависимости        | pip + protobuf      | go + protobuf              |

---

## 📌 Пример строки TSV

```
idfa	abc123	55.75	37.61	101,102,103
```

---

## 📚 Protobuf-схема

```proto
message UserApps {
  required double lat = 1;
  required double lon = 2;
  repeated uint32 apps = 3;
}
```
