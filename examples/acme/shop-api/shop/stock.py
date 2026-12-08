"""Quantities on hand, read from data/stock.csv (columns: sku, name, qty)."""

import csv
from pathlib import Path

STOCK_CSV = Path(__file__).resolve().parent.parent / "data" / "stock.csv"


class OutOfStock(Exception):
    pass


def load_stock(path=STOCK_CSV):
    with open(path, newline="") as handle:
        return {row["sku"]: int(row["qty"]) for row in csv.DictReader(handle)}


def check_available(stock, sku, qty):
    if stock.get(sku, 0) < qty:
        raise OutOfStock(f"{sku}: only {stock.get(sku, 0)} left")
