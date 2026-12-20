# Уведомления по заказам

[← Оглавление API](../../README.md)

> Планируемый API. Контракт для согласования с фронтендом.

Покупатель получает уведомление при создании заказа и при каждой смене его статуса.

Для всех запросов обязателен HTTP-заголовок

```http
Authorization: Bearer $(accessToken)
```

Общие ошибки

- `status_code`: 401 — токен отсутствует или истёк.
- `status_code`: 403 — `id` покупателя в URL отличается от ID в токене.
- `status_code`: 400 — неверный формат параметров или тела запроса.

### GET /api/v1/buyers/{id}/notifications

#### Request

Параметры запроса необязательны.

- `limit` = `Int` — количество уведомлений на странице. По умолчанию 20, допустимо от 1 до 100.
- `cursor` = `String` — значение `nextCursor` предыдущей страницы. Для первой страницы опустите параметр.
- `unreadOnly` = `Boolean` — при `true` вернуть только непрочитанные. По умолчанию `false`. При смене фильтра начните с первой страницы.

#### Response

- `status_code`: 200
- `Body`:

```json
{
  "notifications": [
    {
      "id": 15,
      "orderId": 123,
      "title": "Заказ оформлен",
      "message": "Заказ №123 принят в обработку",
      "statusId": 1,
      "isRead": false,
      "createdAt": "2026-12-18T15:30:00Z"
    }
  ],
  "unreadCount": 1,
  "nextCursor": ""
}
```

Сначала идут новые уведомления. `statusId` — статус заказа на момент события. `unreadCount` учитывает все непрочитанные уведомления покупателя. Пустая строка в `nextCursor` означает последнюю страницу. При отсутствии уведомлений `notifications` равен `[]`.

### GET /api/v1/buyers/{id}/notifications/unread-count

Счётчик для колокольчика.

#### Request

**Пустой**

#### Response

- `status_code`: 200
- `Body`:

```json
{"unreadCount": 4}
```

### PATCH /api/v1/buyers/{id}/notifications/{notificationId}

Отметить одно уведомление прочитанным.

#### Request

`Body` (`application/json`)

```json
{"isRead": true}
```

Допустимо только значение `true`.

#### Response

- `status_code`: 204 — уведомление прочитано, включая повторный запрос. Тело пустое.
- `status_code`: 404 — у покупателя нет уведомления с таким ID.

### PATCH /api/v1/buyers/{id}/notifications/read-all

Отметить все текущие уведомления покупателя прочитанными.

#### Request

**Пустой**

#### Response

- `status_code`: 204 — тело пустое. Повторный вызов также возвращает 204.
