import os

from dotenv import load_dotenv
from requests import get


def fetch(day: int) -> any:

    load_dotenv()

    resp = get(
        f"https://adventofcode.com/2026/day/{day}/input",
        cookies={"session": os.getenv("AOC_SESSION")},
        headers={"User-Agent": "github.com/Marcel-ICMC/advent-of-code"},
    )

    resp.raise_for_status()
    return resp.text
