"""Unit prices in cents, keyed by SKU. Quantities on hand live in data/stock.csv."""

PRICES = {
    "ETH-250": 1850,
    "COL-250": 1600,
    "SUM-1K": 4200,
    "GRIND-HAND": 5900,
    "V60-02": 2400,
    "FILTERS-100": 700,
}


def unit_cents(sku):
    try:
        return PRICES[sku]
    except KeyError:
        raise ValueError(f"unknown sku: {sku}") from None
