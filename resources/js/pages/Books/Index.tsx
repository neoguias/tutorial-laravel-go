import { Form, router } from '@inertiajs/react';

type Status = 'pending' | 'reading' | 'read';

type Book = {
    id: number;
    title: string;
    author: string;
    status: Status;
};

const labels: Record<Status, string> = {
    pending: 'Pendiente',
    reading: 'Leyendo',
    read: 'Leído',
};

const badges: Record<Status, string> = {
    pending: 'bg-stone-100 text-stone-700',
    reading: 'bg-amber-100 text-amber-800',
    read: 'bg-emerald-100 text-emerald-800',
};

export default function Index({ books }: { books: Book[] }) {
    return (
        <main className="mx-auto max-w-2xl px-4 py-12 text-stone-900">
            <h1 className="text-3xl font-semibold">Mi lista de lectura</h1>
            <p className="mt-2 text-stone-600">
                Los libros que quiero leer, los que estoy leyendo y los que ya he terminado.
            </p>

            <Form action="/books" method="post" resetOnSuccess className="mt-8 rounded-lg border border-stone-200 p-4">
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <div>
                                <label htmlFor="title" className="block text-sm font-medium">
                                    Título
                                </label>
                                <input
                                    id="title"
                                    name="title"
                                    type="text"
                                    className="mt-1 w-full rounded-md border border-stone-300 px-3 py-2"
                                />
                                {errors.title && <p className="mt-1 text-sm text-red-600">{errors.title}</p>}
                            </div>
                            <div>
                                <label htmlFor="author" className="block text-sm font-medium">
                                    Autor
                                </label>
                                <input
                                    id="author"
                                    name="author"
                                    type="text"
                                    className="mt-1 w-full rounded-md border border-stone-300 px-3 py-2"
                                />
                                {errors.author && <p className="mt-1 text-sm text-red-600">{errors.author}</p>}
                            </div>
                        </div>
                        <button
                            type="submit"
                            disabled={processing}
                            className="mt-4 rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white disabled:opacity-50"
                        >
                            Añadir libro
                        </button>
                    </>
                )}
            </Form>

            {books.length === 0 ? (
                <p className="mt-8 text-stone-600">Todavía no has añadido ningún libro.</p>
            ) : (
                <ul className="mt-8 divide-y divide-stone-200 rounded-lg border border-stone-200">
                    {books.map((book) => (
                        <li key={book.id} className="flex items-center justify-between gap-4 p-4">
                            <div>
                                <p className="font-medium">{book.title}</p>
                                <p className="text-sm text-stone-600">{book.author}</p>
                            </div>
                            <div className="flex items-center gap-3">
                                <span className={`rounded-full px-2 py-1 text-xs font-medium ${badges[book.status]}`}>
                                    {labels[book.status]}
                                </span>
                                <select
                                    aria-label={`Estado de ${book.title}`}
                                    value={book.status}
                                    onChange={(event) =>
                                        router.patch(
                                            `/books/${book.id}`,
                                            { status: event.target.value },
                                            { preserveScroll: true },
                                        )
                                    }
                                    className="rounded-md border border-stone-300 px-2 py-1 text-sm"
                                >
                                    {Object.entries(labels).map(([value, label]) => (
                                        <option key={value} value={value}>
                                            {label}
                                        </option>
                                    ))}
                                </select>
                                <button
                                    type="button"
                                    onClick={() => router.delete(`/books/${book.id}`, { preserveScroll: true })}
                                    className="text-sm text-red-600 hover:underline"
                                >
                                    Borrar
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </main>
    );
}
