#!/bin/bash
# coverage.sh - скрипт для анализа покрытия кода

echo "=== ТЕСТИРОВАНИЕ И ПОКРЫТИЕ ==="
echo ""

# Создаем директорию для отчетов
mkdir -p coverage

echo "1. Запуск всех тестов..."
echo "------------------------"

# Запускаем тесты с покрытием ВСЕХ файлов в пакете
if go test -v -coverprofile=coverage/coverage.out -coverpkg=./... .; then
    echo " Тесты прошли успешно"
else
    echo " Некоторые тесты провалены"
    echo "Продолжаем анализ покрытия..."
fi

echo ""
echo "2. Анализ покрытия..."
echo "---------------------"

# Статистика покрытия
echo "Общее покрытие кода:"
go tool cover -func=coverage/coverage.out | tail -1

echo ""
echo "Подробное покрытие по файлам:"
echo "------------------------------"
go tool cover -func=coverage/coverage.out

echo ""
echo "3. Генерация HTML отчета..."
go tool cover -html=coverage/coverage.out -o coverage/report.html
echo " HTML отчет создан: coverage/report.html"

echo ""
echo "4. Проверка."
echo "--------------------------------------"
COVERAGE=$(go tool cover -func=coverage/coverage.out | grep total: | awk '{print $3}' | sed 's/%//')
echo "Текущее покрытие: ${COVERAGE}%"

if (( $(echo "$COVERAGE >= 95" | bc -l 2>/dev/null || echo "$COVERAGE" ) >= 95 )); then
    echo " "
else
    echo ""
    echo "Требуется добавить тесты для недостающих частей кода"
fi

# Создаем текстовую сводку
go tool cover -func=coverage/coverage.out > coverage/summary.txt

echo ""
echo "5. Самые низкие показатели покрытия:"
echo "-----------------------------------"
go tool cover -func=coverage/coverage.out | sort -k 3 -n | head -10

echo ""

