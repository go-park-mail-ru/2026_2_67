## API

### GET /api/v1/buyers/{id}/basket

#### Request
`HTTP`-заголовок:
```
Authorization: Bearer $(accessToken)
```

#### Response
- Если `Body` имеет неверный формат:
  - `status_code`: 400

- Если пользователь с `id` не существует:
  - `status_code`: 404

-  Если `accessToken` неверен:
  - `status_code`: 401

- Если `id` в `accessToken` не совпадает с `id` в `URL`:
  `status_code`: 403

- Если все успешно:
  - `status_code`: 200
  - `Body`:
  ```json
  {
    "basketProducts": [
      {
        "id": Int,
        "category": String,
        "name": String,
        "pictureUrl": String,
        "price": Float,
        "discount": Int,
        "priceResult": Float,
        "count": Int
      }
    ],
    "basketSum": Float,
    "basketSumResult": Float
  }
  ```

### POST /api/v1/buyers/{id}/basket/products

#### Request
`HTTP`-заголовок:
```
Authorization: Bearer $(accessToken)
```

`Body`:
```json
{
  "productId": Int,
  "count": Int
}
```

#### Response
- Если `Body` имеет неверный формат:
  - `status_code`: 400

- Если пользователь с `id` не существует:
  - `status_code`: 404
  - `Body`:
  ```json
  {
    "errMessage": "не найден пользователь с id = $(id)"
  }
  ```

-  Если `accessToken` неверен:
  - `status_code`: 401

- Если `id` в `accessToken` не совпадает с `id` в `URL`:
  `status_code`: 403

- Если `productId` неверен:
  - `status_code`: 404
  - `Body`:
  ```json
  {
    "errMessage": "не найден товар с id = $(id)"
  }
  ```

- Если `count` меньше 1 или итоговое количество превышает остаток, API возвращает 422 с полем `errMessage`. При превышении остатка `availableCount` содержит максимальное общее количество товара в корзине, включая уже добавленные единицы.

  ```json
  {"errMessage": "Доступное количество товара: 5", "availableCount": 5}
  ```

- Если все успешно:
  - `status_code`: 200


### PATCH /api/v1/buyers/{buyer_id}/basket/products/{product_id}

#### Request
`HTTP`-заголовок:
```
Authorization: Bearer $(accessToken)
```
`Body`:
```json
{
  "count": Int
}
```

`count` в `Body` - это новое количество товара, которое будет в корзине. Если требуется удалить, стоит установить `count` = `0`.

#### Response
- Если `Body` имеет неверный формат:
  - `status_code`: 400

- Если не существует `buyer_id`:
  - `status_code`: 404
  - `Body`:
  ```json
  {
    "errMessage": "не найден пользователь с id = $(buyer_id)"
  }
  ```

- Если не существует `product_id`:
  - `status_code`: 404
  - `Body`:
  ```json
  {
    "errMessage": "не найден товар с id = $(product_id)"
  }
  ```

- Если `count` меньше 0 или итоговое количество превышает остаток, API возвращает 422 с полем `errMessage`. При превышении остатка `availableCount` содержит максимальное общее количество товара в корзине, включая уже добавленные единицы.

  ```json
  {"errMessage": "Доступное количество товара: 5", "availableCount": 5}
  ```

- Если все успешно:
  - `status_code`: 200

### POST /api/v1/buyers/{id}/basket/preview

Позволяет отобразить через сколько будет заказ и скидку благодаря промокоду.

#### Request
`HTTP`-заголовок:
```
Authorization: Bearer $(accessToken)
```
```json
{
  "longitude": Float,
  "latitude": Float,
  "promocode": String
}
```

#### Response
- Если `Body` имеет неверный формат:
  - `status_code`: 400

- Если пользователь с `id` не существует:
  - `status_code`: 404

- Если `accessToken` неверен:
  - `status_code`: 401

- Если невалидные данные в `Body`:
  - `status_code`: 422
  - `Body`:
  ```json
  {
    "errMessage": "Body содержит неверные данные",
    "longitudeErrMessage": String,
    "latitudeErrMessage": String,
    "promocodeErrMessage": String
  }
  ```

- Если при заказе произошла ошибка (к примеру, товары закончились):
  - `status_code`: 422
  - `Body`:
  ```json
  {
    "errMessage": "при создании заказа произошла ошибка",
    "productsErr": [
      {
        "productId": Int,
        "name": String,
        "seller": String,
        "errMessage": String
      }
    ]
  }
  ```

- Если все успешно:
  - `status_code`: 200
  - `Body`:
  ```json
  {
    "products": [
      {
        "name": String,
        "price": Float,
        "discount": Float,
        "priceWithPromocode": Float,
        "priceWithDiscount": Float,
        "priceResult": Float
      }
    ],
    "expectedDeliveryDate": String,
    "pickupPoint": {
      "longitude": Float,
      "latitude": Float
    },
    "price": Float,
    "priceWithPromocode": Float,
    "priceWithDiscount": Float,
    "priceResult": Float
  }
  ```

### GET /api/v1/buyers/{id}/basket/is_valid

#### Request
`HTTP`-заголовок `Authorization: Bearer $(accessToken)`

#### Response

- Если покупатель не авторизован:
  - `status_code`: 401

- Если `id` в `accessToken` не совпадает с URL-вским:
  - `status_code`: 403

- Если корзина актуальна:
  - `status_code`: 200

- Если какие-то продукты в корзине заказать нельзя:
  - `status_code`: 422
  - `Body`:
  ```json
  {
    "products": [
      {
        "id": Int,
        "newAvailableCount": Int
      }
    ]
  }
  ```
