# YML Converter

Создать консольное приложение на php\golang, которое по АПИ(GraphQl) будет получать данные о категориях/товарах и записывать их в YML (Yandex Market Language) файл с соответствующей разметкой.

Магазин: https://demo.beseller.com (https://beseller.by/platforma/demo.html)
API: https://demo.beseller.com/graphql?token=c2b05afc61b8d243e0c10b46a677cbf4eb98d09c

Краткое описание:
- необходимые API запросы filterCategory [Category], filterProduct [Product]
- только товары со статусом 1 - новинка (statusId)
- пример файла https://yandex.ru/support/edadeal-partner/ru/_examples/yml_example
- GraphQl API является самодокументируемым, самый простой способ получить список запросов  - использовать клиент поддерживающий GraphQl, например Postman


Пример CURL запроса на получение списка категорий с названиями
curl -X POST https://demo.beseller.com/graphql?token=c2b05afc61b8d243e0c10b46a677cbf4eb98d09c -H "Content-Type: application/json" -d '{"query":"query FilterCategory { filterCategory { name } }"}'
