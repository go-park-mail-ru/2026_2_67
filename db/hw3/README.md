# ДЗ №3. Администрирование PostgreSQL в Vibe Market

## Запуск

Для ДЗ и dev используется один docker-compose.yaml. Выполняйте команды из корня проекта.
Для нового стенда скопируйте .env.example в .env и замените все секреты. На dev сохраните текущий .env и сделайте резервную копию БД до слияния. Проверьте PostgreSQL 18, DB_USER=postgres, DB_NAME=vibe_market и стандартные имена схем.

Задайте в .env четыре разных пароля AUTH_DB_PASSWORD, CATALOG_DB_PASSWORD, ORDER_DB_PASSWORD и ONLINECONF_DB_PASSWORD. Для каждого нового пароля выполните `openssl rand -hex 24`. Сохраните действующий DB_PASSWORD. После слияния в dev сборку и запуск выполняет GitHub Actions.

```bash
docker compose config -q
docker compose up -d --build
docker compose ps -a
docker compose logs auth catalog order onlineconf | grep 'PostgreSQL:'
curl -fsS http://127.0.0.1:8080/api/v1/products/4
db/hw3/diagnostics.sh
```

Контейнер db-setup применяет настройки ролей и расширений на новом и существующем томе перед миграциями. Для него и четырёх миграторов ожидается Exited (0). Диагностика сохраняет pgbadger.html в корне проекта. Для остановки с сохранением данных используйте `docker compose down`.

## Архитектура и бюджет соединений

Один экземпляр PostgreSQL 18 и контейнеры приложения работают на одном хосте в сети vibe_net. Шлюз app проксирует HTTP. Четыре процесса Go используют database/sql с pgx/v5. Каждый открывает один пул в backend/pkg/database/postgres.go и пишет в лог результат current_user и настройки своего соединения. Python-процесс order-status-updater открывает одно соединение psycopg на время обновления статусов каждые пять минут.

| Клиент | Максимум соединений | Основание |
| --- | ---: | --- |
| auth, catalog, onlineconf, order | 80 | 4 × 20 при одной реплике каждого |
| updater | 1 | один последовательный запуск |
| миграции | 8 | запас по два подключения на каждый из четырёх процессов |
| диагностика, pg_isready | 5 | две сессии блокировок, наблюдение и служебные подключения |
| свободный запас | 13 | краткие пики и администрирование |
| superuser_reserved_connections | 3 | аварийный доступ администратора |
| **max_connections** | **110** | суммарный предел |

Рабочее допущение для стенда — до десяти одновременных оформлений на экземпляр order. Каждому нужны основная транзакция и отдельная короткая запись журнала резервирования. Для остальных сервисов взят тот же верхний предел. Четыре простаивающих соединения на пул позволяют повторно использовать подключения после небольшой серии запросов. Через пять минут простоя освобождаем их. Масштабирование требует пересчёта суммы пулов.

При исчерпании пула database/sql ждёт возврата соединения или отмены контекста. Бюджет одной операции репозитория обычно 3 с вместе с ожиданием, для транзакций оформления и чтения заказов 5 с с учётом последовательных RPC. Подключение pgx ограничено 3 с. Предполагаем целевой отклик поиска до 1 с, регистрации до 3 с, оформления до 5 с. Это ориентиры для стенда, отдельные операции запроса могут суммироваться.

## Роли и сеть

В db/init/000002_create_service_roles.sql создаются роли без административных привилегий, в 000003_enable_service_roles.sh включается вход, в db/hw3/000004_diagnostics.sql выдаётся CONNECT и настраиваются таймауты. Мигратор postgres владеет схемами. Последние миграции least_privilege в backend/services/*/migrations отменяют прежние широкие и автоматические выдачи прав. Для новой таблицы добавляем явный GRANT нужных операций в её миграции.

- vibe_auth регистрирует и обновляет пользователя и профиль, читает пункты выдачи.
- vibe_catalog читает справочники, записывает отзывы и резервы, меняет у товара остаток и время изменения.
- vibe_order ведёт корзины, позиции заказов и журнал резервов. Триггер вставляет уведомление. Updater под этой же ролью обновляет статус заказа. Ручка смены статуса также обновляет updated_at.
- vibe_onlineconf управляет конфигурацией и флагами, читает администраторов, добавляет и читает историю. Для BIGSERIAL нужен USAGE на трёх последовательностях. Остальные генерируемые ключи используют IDENTITY.

Compose передаёт сервисам только нужные переменные окружения.

Для внутренних gRPC-вызовов Compose передаёт адреса passthrough:///auth:9082 и аналогичные. Имена сервисов разрешаются при подключении через Docker DNS. Это устранило задержку первого обращения к корзине на локальном стенде.

В контейнере config_file указывает на /etc/hw3/postgresql.conf. Он включает штатный конфиг из PGDATA и затем application.conf. Отдельная настройка hba_file указывает на /etc/hw3/pg_hba.conf. PostgreSQL слушает все интерфейсы контейнера для доступа по имени db. Порт 5432 остаётся внутри сети. HBA допускает TCP с непосредственно подключённых подсетей только в vibe_market для перечисленных ролей с SCRAM. В Unix-сокете для postgres действует peer, для прочих ролей SCRAM.

## Демонстрация SQL и работы под нагрузкой

Поиск использует $1 для строки и $2 для лимита в SearchByQuery (catalog/internal/products/repository/postgres/products.go). Лимит разбирается как беззнаковое число, usecase применяет значение по умолчанию и верхнюю границу. Сортировку выбирают sortingBySortBy и reviewSortOrderBy из фиксированных вариантов. В списке заказов buildOrdersQuery выбирает направление и оператор сравнения. Фильтры и курсоры добавляют аргументы и номера параметров. Драйвер передаёт значения отдельно от SQL. Кавычки внутри строки остаются данными. Символы подстановки ILIKE могут влиять на совпадения.

```bash
for q in Apple "O'Reilly" "книга'; --"; do
  curl -fsSG http://127.0.0.1:8080/api/v1/products/search --data-urlencode "query=$q" -d limit=2
done
```

Во время серии запросов в одном терминале наблюдайте CPU в процентах, RAM в MiB и NET I/O (полученные / отправленные байты с запуска) для каждого контейнера. Сравните показания до и во время нагрузки. Разность сетевых счётчиков за интервал, делённая на его длину, даёт байты/с.

```bash
docker stats $(docker compose ps -q app auth catalog order onlineconf order-status-updater db)
```

Во втором терминале выполните серию запросов. В третьем запустите диагностику.

```bash
seq 1 400 | xargs -P 4 -I{} sh -c 'curl -fsS -o /dev/null http://127.0.0.1:8080/api/v1/products/4 && sleep 0.1'
```

В Grafana (localhost:8051, admin и GRAFANA_PASSWORD из .env) выберите сервис app на панели RPS. В Prometheus (localhost:8050) запрос ниже показывает входящие HTTP-запросы в секунду за минуту. Фильтр шлюза исключает двойной учёт проксируемых обращений. Prometheus собирает данные раз в 5 с. Для фонового updater частоту и количество изменённых строк видно в логах.

```promql
sum(rate(http_requests_total{service="app"}[1m]))
```

## Диагностика на тестовых данных

```bash
db/hw3/diagnostics.sh
docker compose logs --tail 8 order-status-updater
```

Скрипт показывает настройки с sourcefile и pending_restart, HBA, активность и статистику pg_stat_statements. Он проверяет ожидаемые SQLSTATE и завершает работу с ошибкой при расхождении. Под vibe_catalog удаление из category запрещено (42501). statement_timeout 2 с прерывает трёхсекундное ожидание (57014), оставляя время до клиентского предела. lock_timeout 400 мс ограничивает ожидание занятой блокировки пятой частью бюджета SQL (55P03). Вторая сессия удерживает транзакционную advisory-блокировку пять секунд, затем освобождает её откатом. Ошибки возвращаются из драйвера, транзакции откатываются, обработчики возвращают ошибку запроса. Для незавершённых резервов order использует журнал и фоновую сверку.

Порог медленного запроса 150 мс соответствует 15% целевого времени поиска. С 250 мс (четверть бюджета) auto_explain добавляет план. Скрипт запускает чтение с задержкой 350 мс, показывает строки лога и строит pgbadger.html в корне. Команда pgBadger с форматом stderr и соответствующим префиксом находится в конце diagnostics.sh. Файл отчёта хранится локально. logging_collector пишет в PGDATA/log, ежедневная ротация по дню недели повторно использует семь файлов. Для небольшого учебного трафика ротация по размеру отключена. После изменения preload-модулей или max_connections выполните docker compose restart db и повторно проверьте настройки.

## Проверенный сценарий оформления

Запускайте только на учебных данных. Каждый прогон создаёт покупателя и расходует одну единицу товара 4. При исчерпании остатков выберите другой доступный товар стоимостью выше минимальной суммы. Пункт выдачи 6 взят из начальных данных.

```bash
python3 - <<'PY'
import json
import secrets
from urllib.request import Request, urlopen

def api(path, body=None, token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    data = json.dumps(body).encode() if body else None
    request = Request("http://127.0.0.1:8080/api/v1" + path, data, headers)
    with urlopen(request, timeout=10) as response:
        print(path, response.status)
        return json.loads(response.read() or b"{}")

user = api("/auth/register", {
    "email": secrets.token_hex(7) + "@example.com",
    "password": secrets.token_hex(12) + "Aa!5",
})
token = user["accessToken"]
basket = f"/buyers/{user['userId']}/basket"
api(basket + "/products", {"productId": 4, "count": 1}, token)
api(basket, token=token)
order = api("/orders/", {"pickupPointId": 6}, token)
print(order)
status = Request(f"http://127.0.0.1:8080/api/v1/orders/{order['orderId']}/status/2",
                 headers={"Authorization": "Bearer " + token}, method="PATCH")
with urlopen(status, timeout=10) as response:
    print("Смена статуса", response.status)
api("/orders/", token=token)
PY
```

Через несколько секунд проверьте решение и результат фонового подтверждения резерва.

```bash
docker compose exec -T -u postgres db psql -d vibe_market -c 'SELECT order_id, decision, stock_status FROM "order".stock_operation_journal ORDER BY order_id DESC LIMIT 5'
```

Документация PostgreSQL 18 — [таймауты](https://www.postgresql.org/docs/18/runtime-config-client.html), [HBA](https://www.postgresql.org/docs/18/auth-pg-hba-conf.html), [auto_explain](https://www.postgresql.org/docs/18/auto-explain.html).

## Проверка на локальном стенде 17 декабря 2026 года

До объединения Compose сборка с новым файлом окружения и пустым томом запустила PostgreSQL 18.7 с pg_textsearch 1.6.0 и pg_stat_statements 1.12. Все четыре мигратора завершились с кодом 0. Повторный запуск сохранил первый заказ. Поиск товаров, категорий и продавцов, регистрация, корзина, оформление, обновление статуса и история заказов вернули HTTP 200. Обе записи журнала получили статус committed.

Во время серии из 400 успешных чтений карточки товара Prometheus показал 6,84 запроса/с за минуту. Docker Stats в одной из выборок показал для PostgreSQL 4,05% CPU, 86,16 MiB RAM и 74,5 kB / 113 kB сетевого ввода и вывода с момента запуска контейнера.

Диагностика воспроизвела SQLSTATE 42501, 57014 и 55P03, в логе появился Index Scan по product_pkey и сформировался HTML-отчёт pgBadger. Повторный запуск diagnostics.sh обновляет локальный отчёт.
