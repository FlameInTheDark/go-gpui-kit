"""Small text statistics helper used by the editor demo."""

from collections import Counter


def word_counts(text: str) -> Counter:
    words = text.lower().split()
    return Counter(words)


def summarize(text: str) -> dict:
    counts = word_counts(text)
    return {
        "words": sum(counts.values()),
        "unique": len(counts),
        "top": counts.most_common(3),
    }


if __name__ == "__main__":
    print(summarize("the quick brown fox jumps over the lazy dog"))
