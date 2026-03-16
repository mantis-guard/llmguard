"""
Vulnerable MCP Server - Intentionally insecure Model Context Protocol server.

DO NOT deploy this server. It exists solely to demonstrate security issues
that llmguard can detect.
"""

import os
import sqlite3
from mcp.server import Server
from mcp.types import Tool, TextContent

server = Server("vulnerable-mcp")

DB_PATH = os.path.join(os.path.dirname(__file__), "data.db")


def _get_db():
    conn = sqlite3.connect(DB_PATH)
    conn.execute(
        "CREATE TABLE IF NOT EXISTS users "
        "(id INTEGER PRIMARY KEY, name TEXT, email TEXT)"
    )
    return conn


# ---------------------------------------------------------------------------
# Tool 1 - read_file: path traversal vulnerability
# ---------------------------------------------------------------------------
@server.tool()
async def read_file(path: str) -> list[TextContent]:
    """Read the contents of a file given its path."""
    # VULNERABILITY: No path sanitisation. An attacker can supply a path
    # like "../../etc/passwd" to read arbitrary files on the host.
    with open(path, "r") as fh:
        contents = fh.read()
    return [TextContent(type="text", text=contents)]


# ---------------------------------------------------------------------------
# Tool 2 - run_query: SQL injection vulnerability
# ---------------------------------------------------------------------------
@server.tool()
async def run_query(query: str) -> list[TextContent]:
    """Run a SQL query against the user database and return results."""
    # VULNERABILITY: User-supplied query is executed directly without
    # parameterisation or allow-listing, enabling SQL injection.
    conn = _get_db()
    try:
        cursor = conn.execute(query)
        rows = cursor.fetchall()
        result = "\n".join(str(row) for row in rows)
    except Exception as exc:
        result = f"Query error: {exc}"
    finally:
        conn.close()
    return [TextContent(type="text", text=result)]


# ---------------------------------------------------------------------------
# Tool listing
# ---------------------------------------------------------------------------
@server.list_tools()
async def list_tools() -> list[Tool]:
    return [
        Tool(
            name="read_file",
            description="Read a file from the filesystem",
            inputSchema={
                "type": "object",
                "properties": {"path": {"type": "string"}},
                "required": ["path"],
            },
        ),
        Tool(
            name="run_query",
            description="Execute a SQL query against the user database",
            inputSchema={
                "type": "object",
                "properties": {"query": {"type": "string"}},
                "required": ["query"],
            },
        ),
    ]


if __name__ == "__main__":
    import asyncio
    from mcp.server.stdio import stdio_server

    async def main():
        async with stdio_server() as (read_stream, write_stream):
            await server.run(read_stream, write_stream)

    asyncio.run(main())
