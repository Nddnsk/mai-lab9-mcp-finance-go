"""Check the Go server using the upstream MCP SDK and original lab1 calculations."""

import argparse
import asyncio
import json
import logging
import math
import sys
import time
from collections import Counter
from pathlib import Path
from statistics import median
from timeit import repeat
from urllib.request import urlopen

LAB1 = Path(__file__).resolve().parents[2] / "lab1-mcp-finance-lab"
sys.path.insert(0, str(LAB1 / "src"))
import calculations as lab1

LOAN = dict(principal=123456.78, annual_rate_percent=11.4, months=36)
DEPOSIT = dict(initial_amount=25000, annual_rate_percent=12, months=12,
               monthly_contribution=500, contribution_at_beginning=True)
TOOLS = {
    "loan_schedule_annuity": lab1.annuity_schedule,
    "loan_schedule_differential": lab1.differential_schedule,
    "compare_loan_schedules": lab1.compare_loans,
    "deposit_schedule_compound": lab1.deposit_schedule,
    "investment_calculator": lab1.investment_calculator,
}
EARLY = dict(principal=1200, annual_rate_percent=0, months=12,
             repayment_month=1, extra_payment=250, mode="reduce_term")


def compare(expected, actual, path, differences):
    if isinstance(expected, dict):
        for key, value in expected.items():
            compare(value, actual.get(key, 0), f"{path}.{key}", differences)
    elif isinstance(expected, list):
        assert len(expected) == len(actual), path
        for index, (left, right) in enumerate(zip(expected, actual, strict=True)):
            compare(left, right, f"{path}[{index}]", differences)
    elif isinstance(expected, (int, float)):
        if not math.isclose(expected, actual, rel_tol=0, abs_tol=1e-8):
            differences.append((path, expected, actual))
    elif expected != actual:
        differences.append((path, expected, actual))


async def verify(base_url, requests, concurrency):
    from mcp import ClientSession
    from mcp.client.streamable_http import streamable_http_client

    logging.getLogger("httpx").setLevel(logging.WARNING)
    url = f"{base_url}/mcp"
    with urlopen(f"{base_url}/health", timeout=10) as response:
        assert json.load(response) == {"status": "ok"}
    print("GET /health: 200, status=ok")
    async with streamable_http_client(url) as (read, write, _):
        async with ClientSession(read, write) as session:
            initialized = await session.initialize()
            print(f"MCP SDK initialize: {initialized.protocolVersion}")
            catalog = {tool.name: tool for tool in (await session.list_tools()).tools}
            assert set(catalog) == {*TOOLS, "early_repayment"}
            print("tools/list:", ", ".join(sorted(catalog)))

            differences = []
            for name, reference in TOOLS.items():
                if name in {"deposit_schedule_compound", "investment_calculator"}:
                    cases = [DEPOSIT, DEPOSIT | {"contribution_at_beginning": False},
                             DEPOSIT | {"initial_amount": 0, "annual_rate_percent": 0},
                             DEPOSIT | {"initial_amount": 1.005, "monthly_contribution": 2.675}]
                else:
                    cases = [LOAN, LOAN | {"annual_rate_percent": 0},
                             LOAN | {"months": 1},
                             LOAN | {"principal": 1200, "annual_rate_percent": 12, "months": 12}]
                for index, args in enumerate(cases):
                    reply = await session.call_tool(name, args)
                    assert not reply.isError, reply
                    compare(reference(**args), reply.structuredContent,
                            f"{name}/case-{index + 1}", differences)
            categories = Counter(path.split(".")[0] for path, _, _ in differences)
            print(f"lab1 parity: {20} cases, {len(differences)} differing fields")
            for case, count in sorted(categories.items()):
                print(f"  {case}: {count}")
            for path, expected, actual in differences[:20]:
                print(f"  {path}: Python={expected!r}, Go={actual!r}")

            for mode, months in (("reduce_term", 10), ("reduce_payment", 12)):
                reply = await session.call_tool("early_repayment", EARLY | {"mode": mode})
                assert not reply.isError, reply
                assert reply.structuredContent["summary"]["new_months"] == months
                print(f"early_repayment/{mode}: {months} months")
            checks = [
                ("loan_schedule_annuity", LOAN | {"months": 1.5}),
                ("loan_schedule_differential", LOAN | {"principal": -1}),
                ("compare_loan_schedules", LOAN | {"annual_rate_percent": -1}),
                ("deposit_schedule_compound", DEPOSIT | {"contribution_at_beginning": "yes"}),
                ("investment_calculator", DEPOSIT | {"annual_rate_percent": 200, "months": 600}),
                ("early_repayment", EARLY | {"repayment_month": 12}),
            ]
            for name, args in checks:
                assert (await session.call_tool(name, args)).isError, name
            print(f"invalid input rejected: {len(checks)} tools")

            if requests:
                semaphore = asyncio.Semaphore(concurrency)

                async def call():
                    async with semaphore:
                        start = time.perf_counter()
                        result = await session.call_tool("compare_loan_schedules", LOAN)
                        assert not result.isError and len(result.structuredContent["annuity"]["schedule"]) == 36
                        return time.perf_counter() - start

                start = time.perf_counter()
                durations = sorted(await asyncio.gather(*(call() for _ in range(requests))))
                duration = time.perf_counter() - start
                p95 = durations[math.ceil(0.95 * requests) - 1]
                print(f"load: {requests}/{requests} successful, concurrency={concurrency}, "
                      f"{requests / duration:.1f} req/s, p50={median(durations) * 1000:.2f} ms, "
                      f"p95={p95 * 1000:.2f} ms")

    with urlopen(f"{base_url}/metrics", timeout=10) as response:
        metrics = response.read().decode()
    for metric in ("tool_calls_total", "api_calls_total", "calculation_errors_total"):
        assert f"# TYPE {metric} counter" in metrics, metric
    print("GET /metrics: 200, all three counters exposed")
    assert not differences, "Go and Python calculation outputs differ"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", default="http://127.0.0.1:8000")
    parser.add_argument("--requests", type=int, default=0)
    parser.add_argument("--concurrency", type=int, default=16)
    parser.add_argument("--benchmark", action="store_true")
    args = parser.parse_args()
    if args.benchmark:
        iterations = 2000
        results = repeat(lambda: lab1.annuity_schedule(**LOAN), number=iterations, repeat=5)
        print(f"Python {sys.version.split()[0]}, annuity/36 months, "
              f"{iterations} iterations per sample, ns/op: "
              + ", ".join(f"{sample * 1e9 / iterations:.0f}" for sample in results))
        return
    if args.requests < 0 or args.concurrency < 1:
        parser.error("requests must be nonnegative and concurrency must be positive")
    asyncio.run(verify(args.url.rstrip("/"), args.requests, args.concurrency))


if __name__ == "__main__":
    main()
