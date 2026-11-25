# itf-kardex-ms

es un microservicio en Go diseñado para actuar como interfaz de gestión de stock: recibe movimientos de inventario en distintos formatos a través de colas de RabbitMQ, los interpreta y normaliza a un modelo común, aplica las reglas de negocio correspondientes y los persiste de forma confiable en base de datos para mantener actualizado el stock y el historial de kardex de la empresa.

## Características

- **Soporte multi-formato:** desacoplamiento de parsers para normalizar payloads entrantes (JSON, XML/IDoc, CSV, etc.) a un modelo canónico de movimiento de stock.
- **Persistencia transaccional:** registro y actualización de activos en base de datos.
- **Ingesta y exposición vía API:** recepción de operaciones y consultas de productos/stock a través de endpoints HTTP.
- **Consumo asíncrono:** lectura de mensajes desde colas de RabbitMQ.
