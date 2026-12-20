"""Telegram plain-text formatting and UTF-16 entity validation."""
import re
from html.parser import HTMLParser
from .json_boundary import loads
from .engine import bad, set_text_entities

STYLES = {
    "b": "bold", "strong": "bold", "i": "italic", "em": "italic",
    "u": "underline", "ins": "underline", "s": "strikethrough",
    "strike": "strikethrough", "del": "strikethrough",
    "tg-spoiler": "spoiler", "span": "spoiler", "a": "text_link",
    "code": "code", "pre": "pre", "blockquote": "blockquote",
    "tg-emoji": "custom_emoji",
}
TYPES = set(STYLES.values()) | {
    "mention", "hashtag", "cashtag", "bot_command", "url", "email",
    "phone_number", "text_mention", "expandable_blockquote",
}


def units(text):
    return len(text.encode("utf-16-le")) // 2


def invalid():
    bad("invalid message entities or parse mode")


def validate(text, entities):
    if isinstance(entities, str):
        try:
            entities = loads(entities)
        except ValueError:
            invalid()
    if not isinstance(entities, list) or len(entities) > 100:
        invalid()
    boundaries = {0}
    end = 0
    for char in text:
        end += units(char)
        boundaries.add(end)
    result = []
    for entity in entities:
        if not isinstance(entity, dict) or not isinstance(entity.get("type"), str) or entity["type"] not in TYPES:
            invalid()
        offset, length = entity.get("offset"), entity.get("length")
        if (type(offset) is not int or type(length) is not int or length <= 0
                or offset not in boundaries or offset + length not in boundaries):
            invalid()
        kind = entity["type"]
        extras = {"text_link": {"url"}, "text_mention": {"user"}, "pre": {"language"},
                  "custom_emoji": {"custom_emoji_id"}}.get(kind, set())
        if set(entity) - {"type", "offset", "length"} - extras:
            invalid()
        if kind == "text_mention":
            user = entity.get("user")
            if not isinstance(user, dict) or type(user.get("id")) is not int or user["id"] <= 0:
                invalid()
        elif extras and kind != "pre" and any(not isinstance(entity.get(key), str) or not entity[key] for key in extras):
            invalid()
        elif kind == "pre" and "language" in entity and not isinstance(entity["language"], str):
            invalid()
        result.append(dict(entity))
    result.sort(key=lambda entity: (entity["offset"], -entity["length"]))
    for index, first in enumerate(result):
        first_end = first["offset"] + first["length"]
        for second in result[index + 1:]:
            if second["offset"] >= first_end:
                break
            a, b = first["type"], second["type"]
            styles = {"bold", "italic", "underline", "strikethrough", "spoiler"}
            quotes = {"blockquote", "expandable_blockquote"}
            if (second["offset"] + second["length"] > first_end
                    or a in ("code", "pre") or b in ("code", "pre")
                    or a in quotes and b in quotes or not (a in styles or b in styles)):
                invalid()
    return result


class HTMLFormatting(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.text = ""
        self.entities = []
        self.stack = []

    def handle_data(self, data):
        self.text += data

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag not in STYLES:
            invalid()
        kind = STYLES[tag]
        extra = {}
        if tag == "span" and attrs != {"class": "tg-spoiler"}:
            invalid()
        if tag == "a":
            if set(attrs) != {"href"} or not attrs.get("href"):
                invalid()
            extra = {"url": attrs["href"]}
        elif tag == "tg-emoji":
            if set(attrs) != {"emoji-id"} or not attrs.get("emoji-id"):
                invalid()
            extra = {"custom_emoji_id": attrs["emoji-id"]}
        elif tag == "blockquote" and set(attrs) == {"expandable"}:
            kind = "expandable_blockquote"
        elif tag == "code" and self.stack and self.stack[-1][0] == "pre":
            if attrs and (set(attrs) != {"class"} or not (attrs["class"] or "").startswith("language-")):
                invalid()
            if (attrs.get("class") or "").startswith("language-"):
                self.stack[-1][3]["language"] = attrs["class"][9:]
            kind = None
        elif attrs and tag != "span":
            invalid()
        self.stack.append((tag, kind, units(self.text), extra))

    def handle_endtag(self, tag):
        if not self.stack or self.stack[-1][0] != tag:
            invalid()
        _, kind, offset, extra = self.stack.pop()
        length = units(self.text) - offset
        if kind and length:
            self.entities.append({"type": kind, "offset": offset, "length": length, **extra})

    def handle_comment(self, data):
        invalid()

    def handle_decl(self, decl):
        invalid()

    def handle_startendtag(self, tag, attrs):
        invalid()


def markdown(text, legacy=False):
    if not legacy and re.search(r"^>", text, re.MULTILINE):
        return quoted_markdown(text)
    delimiters = {"*": "bold", "_": "italic", "`": "code"}
    if not legacy:
        delimiters.update({"__": "underline", "~": "strikethrough", "||": "spoiler"})
    rendered = ""
    entities = []
    stack = []
    index = 0

    def add(kind, start, **extra):
        length = units(rendered) - start
        if length:
            entities.append({"type": kind, "offset": start, "length": length, **extra})

    while index < len(text):
        char = text[index]
        if char == "\\":
            if index + 1 >= len(text):
                invalid()
            rendered += text[index + 1]
            index += 2
            continue
        if text.startswith("```", index):
            end = text.find("```", index + 3)
            if end < 0:
                invalid()
            body = text[index + 3:end]
            extra = {}
            if "\n" in body:
                language, body = body.split("\n", 1)
                if language:
                    extra["language"] = language
            start = units(rendered)
            rendered += body
            add("pre", start, **extra)
            index = end + 3
            continue
        if char == "[":
            match = re.match(r"\[((?:\\.|[^\]\\])*)\]\(((?:\\.|[^)\\])+)\)", text[index:])
            if not match:
                invalid()
            label, nested = markdown(match[1], legacy)
            start = units(rendered)
            rendered += label
            for entity in nested:
                entities.append({**entity, "offset": entity["offset"] + start})
            add("text_link", start, url=re.sub(r"\\(.)", r"\1", match[2]))
            index += len(match[0])
            continue
        if char == "`":
            end = index + 1
            code = ""
            while end < len(text) and text[end] != "`":
                if text[end] == "\\" and end + 1 < len(text):
                    end += 1
                code += text[end]
                end += 1
            if end == len(text):
                invalid()
            start = units(rendered)
            rendered += code
            add("code", start)
            index = end + 1
            continue
        delimiter = next((token for token in ("__", "||", "*", "_", "~")
                          if token in delimiters and text.startswith(token, index)), None)
        if delimiter:
            if stack and stack[-1][0] == delimiter:
                _, start = stack.pop()
                add(delimiters[delimiter], start)
            else:
                stack.append((delimiter, units(rendered)))
            index += len(delimiter)
            continue
        if not legacy and char in "_*[]()~`>#+-=|{}.!":
            invalid()
        rendered += char
        index += 1
    if stack:
        invalid()
    return rendered, entities


def quoted_markdown(text):
    lines = text.split("\n")
    rendered, entities, index = "", [], 0
    while index < len(lines):
        if index:
            rendered += "\n"
        quote = lines[index].startswith(">")
        body = lines[index][1:] if quote else lines[index]
        index += 1
        if quote:
            while index < len(lines) and lines[index].startswith(">"):
                body += "\n" + lines[index][1:]
                index += 1
        expandable = quote and body.endswith("||")
        if expandable:
            body = body[:-2]
        start = units(rendered)
        value, nested = markdown(body)
        rendered += value
        entities.extend({**entity, "offset": entity["offset"] + start} for entity in nested)
        if quote and value:
            entities.append({"type": "expandable_blockquote" if expandable else "blockquote",
                             "offset": start, "length": units(value)})
    return rendered, entities


def format_text(params, field="text", caption=False):
    key = "caption_entities" if caption else "entities"
    text = params.get(field, "" if caption else None)
    if not isinstance(text, str):
        invalid()
    if "parse_mode" in params and key in params:
        invalid()
    mode = params.get("parse_mode")
    if mode is not None:
        if not isinstance(mode, str):
            invalid()
        mode = mode.lower()
        if mode == "html":
            if re.search(r"&(?!amp;|lt;|gt;|quot;|#\d+;|#x[\da-fA-F]+;)", text):
                invalid()
            parser = HTMLFormatting()
            parser.feed(text)
            parser.close()
            if parser.stack:
                invalid()
            text, entities = parser.text, parser.entities
        elif mode in ("markdown", "markdownv2"):
            text, entities = markdown(text, legacy=mode == "markdown")
        else:
            invalid()
        entities = validate(text, entities)
    elif key in params:
        entities = validate(text, params[key])
    else:
        msg = {"text": text}
        set_text_entities(msg)
        entities = msg.get("entities", [])
    if len(text) > (1024 if caption else 4096) or not caption and not text.strip():
        invalid()
    return text, entities


def assign(message, entities, key="entities"):
    if entities:
        message[key] = entities
    else:
        message.pop(key, None)
