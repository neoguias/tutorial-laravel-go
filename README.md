# Lista de lectura con Laravel Go

Una aplicación pequeña para guardar los libros que quieres leer, cada uno con su título, su autor y su estado (pendiente, leyendo o leído). Puedes añadir libros con un formulario validado, cambiar el estado de cada uno y borrarlos.

Está hecha con Laravel Go 0.1.0, el framework web de Laravel escrito en Go sobre `net/http`, con Inertia y React para la interfaz y SQLite como base de datos. Laravel Go está en beta, así que las versiones anteriores a la 1.0 pueden traer cambios incompatibles.

El tutorial completo, paso a paso, está en Neoguias: [Tutorial de introducción a Laravel Go](https://www.neoguias.com/tutorial-laravel-go/).

## Cómo arrancarlo

```bash
cp .env.example .env
laravel key:generate
npm install
laravel migrate
laravel db:seed
laravel dev
```

Abre `http://127.0.0.1:8000`. El seeder carga cuatro libros, uno leído, uno en lectura y dos pendientes. La base de datos es un fichero SQLite en `storage/database.sqlite`, que se crea la primera vez que migras, así que no necesitas instalar ninguna base de datos.

La primera compilación descarga y compila las dependencias y tarda un rato. Las siguientes son incrementales.

Los tests usan SQLite en memoria:

```bash
go test ./...
```

Requiere Go 1.27 o superior, Node.js LTS, Git y la [CLI de Laravel](https://laravel.com/go/docs/installation#installing-the-laravel-cli).

## Dónde está cada cosa

- [`database/migrations/2026_12_02_190452_create_books_table.go`](database/migrations/2026_12_02_190452_create_books_table.go): la migración de `books`, con la columna `status` de tipo enumeración.
- [`models/book.go`](models/book.go): el modelo `Book` y el tipo `ReadingStatus`.
- [`database/factories/book.go`](database/factories/book.go): la factory de libros.
- [`routes/web.go`](routes/web.go): las cuatro rutas de la aplicación.
- [`handlers/books/books.go`](handlers/books/books.go): los handlers, con la validación del formulario y sus mensajes en español.
- [`resources/js/pages/Books/Index.tsx`](resources/js/pages/Books/Index.tsx): la página de Inertia con React, que incluye el formulario y la lista.
- [`database/seeders/seeders.go`](database/seeders/seeders.go): los cuatro libros de ejemplo.
- [`tests/feature/books_test.go`](tests/feature/books_test.go): los tests del listado, el alta, la validación, el cambio de estado y el borrado.
- [`bootstrap/app.go`](bootstrap/app.go): el driver `sqlite.Driver` en lugar de `postgres.Driver`, que es el de por defecto.

## Autor

Creado por [Edu Lázaro](https://edulazaro.com) para [Neoguias](https://www.neoguias.com).

## Licencia

Este ejemplo es software libre con [licencia MIT](LICENSE).
