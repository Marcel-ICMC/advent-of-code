from collections import Counter
from math import prod

from input_fetcher import fetch


def solution(id_list: list[int]):
    most_common = Counter(id_list).most_common()
    return prod(id for (id, count) in most_common[:3]), prod(
        id for (id, count) in most_common[-3:]
    )


print(solution([int(i) for i in fetch(1).split()]))
