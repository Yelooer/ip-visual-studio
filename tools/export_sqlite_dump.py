import json
import sqlite3
import sys
from pathlib import Path


def list_tables(conn: sqlite3.Connection) -> list[str]:
    rows = conn.execute(
        """
        select name
        from sqlite_master
        where type = 'table'
          and name not like 'sqlite_%'
        order by name
        """
    ).fetchall()
    return [row[0] for row in rows]


def row_to_dict(row: sqlite3.Row) -> dict:
    result = {}
    for key in row.keys():
        value = row[key]
        if isinstance(value, bytes):
            result[key] = value.decode("utf-8", errors="ignore")
        else:
            result[key] = value
    return result


def export_sqlite(source: Path, target: Path) -> None:
    conn = sqlite3.connect(source)
    conn.row_factory = sqlite3.Row

    try:
        payload = {"tables": {}}
        for table in list_tables(conn):
            rows = conn.execute(f'SELECT * FROM "{table}"').fetchall()
            payload["tables"][table] = [row_to_dict(row) for row in rows]

        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(
            json.dumps(payload, ensure_ascii=False, indent=2),
            encoding="utf-8",
        )
    finally:
        conn.close()


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: python export_sqlite_dump.py <source.db> <target.json>")
        return 1

    source = Path(sys.argv[1]).resolve()
    target = Path(sys.argv[2]).resolve()

    if not source.exists():
        print(f"source sqlite db not found: {source}")
        return 1

    export_sqlite(source, target)
    print(f"dump exported: {target}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
