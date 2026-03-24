#!/bin/bash
cd "$(dirname "$0")"
echo "🚀 Запуск из $(pwd)"

# Проверяем наличие файла с данными
if [ ! -f "btc_5_data_106000_candles.json" ]; then
    echo "📊 Файл с данными не найден. Создаю тестовые данные..."
    go run generate_test_data.go
fi

# Запускаем бэктест
echo "📈 Запуск бэктестинга..."
go run main.go
