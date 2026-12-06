# Splitting a digest's headline list into parts that each fit one message.

PART_SUFFIX = " (part {n} of {total})"


def split_lines(lines, budget):
    """Groups of consecutive lines, each group at most `budget` characters
    joined with newlines. A single line longer than the budget is cut."""
    parts, current, size = [], [], 0
    for line in lines:
        line = line[:budget]
        extra = len(line) + (1 if current else 0)
        if current and size + extra > budget:
            parts.append(current)
            current, size = [], 0
            extra = len(line)
        current.append(line)
        size += extra
    if current:
        parts.append(current)
    return parts


def digest_header(feed_name, total, part, parts):
    head = f"{feed_name}: {total} new article{'s' if total != 1 else ''}"
    return head + (PART_SUFFIX.format(n=part, total=parts) if parts > 1 else "")
