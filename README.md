# Expensy

A simple command-line tool for recording and tracking personal expenses.

## Description

Expensy is a lightweight CLI application written in Go that helps you quickly log your expenses with details like amount, date, and description.

## Features

- Add expenses with amount, date, and description
- Simple command-line interface
- Fast and lightweight

## Installation

Clone the repository:

```bash
git clone https://github.com/geromt/expensy.git
cd expensy
```

Build the project:

```bash
go build
```

## Usage

Run expensy with the following flags:

```bash
./expensy -add <amount> -date <date> -desc <description>
```

### Flags

- `-add` (float): The expense amount (required)
- `-date` (string): The date of the expense (default: "today")
- `-desc` (string): Description of the expense (optional)

### Examples

Record a simple expense:

```bash
./expensy -add 8.9 -date "2026/02/02" -desc "Coffee"
```

Record an expense with today's date:

```bash
./expensy -add 15.50 -desc "Lunch"
```

## Requirements

- Go 1.25.6 or higher

## License

This project is open source and available under the MIT License.
