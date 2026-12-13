# Laravel for Go + React (Mantine) Starter Kit

## Introduction

A React starter kit for [Laravel for Go](https://laravel.com/go/docs), providing a robust, modern starting point for building Go applications with a React frontend using [Inertia](https://inertiajs.com).

Inertia allows you to build modern, single-page React applications using classic server-side routing and handlers. This lets you enjoy the frontend power of React combined with the backend productivity of Laravel for Go and lightning-fast Vite compilation.

This starter kit is built on the official [Laravel for Go application skeleton](https://github.com/laravel/go) and utilizes React 19, TypeScript, Tailwind, and the [Mantine](https://mantine.dev) component library. It includes login, registration, password reset, email verification, password confirmation, two-factor authentication, and profile, security, and appearance settings.

## Getting Started

The Laravel installer's `--using` option only supports PHP starter kits, so clone this repository instead:

```bash
git clone https://github.com/adrum/laravel-go-react-mantine-starter-kit.git example-app
cd example-app
rm -rf .git && git init

cp .env.example .env
laravel key:generate
laravel migrate

npm install
laravel dev
```

If you don't have the [Laravel CLI](https://laravel.com/go/docs/installation) installed, use `go run .` in place of `laravel` (for example, `go run . migrate`) and `npm run dev` in place of `laravel dev`.

## Documentation

Documentation for Laravel for Go can be found on the [Laravel website](https://laravel.com/go/docs). This project is not an official Laravel starter kit, but the [React starter kit documentation](https://laravel.com/docs/starter-kits) covers most of the frontend.

## Other Starter Kits

Check out my other Laravel starter kits:

- [Laravel React (Mantine) Starter Kit](https://github.com/adrum/laravel-react-mantine-starter-kit): The official Laravel React starter kit, with [Mantine](https://mantine.dev) in place of shadcn/ui.
- [Laravel Rust + React (Mantine) Starter Kit](https://github.com/adrum/laravel-rust-react-mantine-starter-kit): [Laravel for Rust](https://laravel.com/rust/docs) and Inertia with [Mantine](https://mantine.dev).
- [Laravel Jetstream + React (TypeScript) Starter Kit](https://github.com/adrum/laravel-jetstream-react-typescript): Jetstream and Inertia with [HeadlessUI](https://headlessui.com), the closest match to what Jetstream generates.
- [Laravel Jetstream + React (Mantine) Starter Kit](https://github.com/adrum/laravel-jetstream-react-mantine): Jetstream and Inertia with [Mantine](https://mantine.dev).
- [Laravel Jetstream + React (shadcn/ui) Starter Kit](https://github.com/adrum/laravel-jetstream-react-shadcn): Jetstream and Inertia with [shadcn/ui](https://ui.shadcn.com).

## License

The Laravel for Go + React (Mantine) starter kit is open-sourced software licensed under the MIT license.
