
echo "1. Очистка старых отчетов..."
rm -f coverage.out coverage.html
rm -rf coverage_report/

# Создаем директорию для отчетов
mkdir -p coverage_report

echo ""
echo "2. Запуск всех тестов с измерением покрытия..."

if go test -v -coverprofile=coverage.out ./...; then
    echo ""
    echo " Все тесты пройдены успешно!"
else
    echo ""
    echo "Некоторые тесты не прошли"
    echo "  Продолжаем генерацию отчета..."
fi

echo ""
echo "3. Генерация HTML отчета о покрытии..."
echo "---------------------------------------"

go tool cover -html=coverage.out -o coverage.html

cp coverage.html coverage_report/

go tool cover -func=coverage.out > coverage_report/summary.txt

echo ""
echo "4. Статистика покрытия:"
go tool cover -func=coverage.out | tail -1

echo ""
echo "5. Отчеты созданы:"

