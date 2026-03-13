"""
Affidavit Mbot - MTProto agent for Telegram message capture.
Session files should be on tmpfs per security constraint.
"""
import asyncio
import hashlib
import json
import os
import random
import time
from telethon import TelegramClient
from telethon.tl.types import PeerChannel, PeerChat

API_ID = int(os.environ.get("TELEGRAM_API_ID", "0"))
API_HASH = os.environ.get("TELEGRAM_API_HASH", "")
SESSION_NAME = os.environ.get("SESSION_NAME", "affidavit_mbot")
API_URL = os.environ.get("API_URL", "http://localhost:3000")


def content_hash(content: str) -> str:
    return hashlib.sha256(content.encode()).hexdigest()


async def report_message(chat_id: str, msg_id: int, ts: int, content: str, is_edit: bool = False):
    payload = {
        "tenant_id": os.environ.get("TENANT_ID", "default"),
        "chat_id": chat_id,
        "message_id": msg_id,
        "timestamp": ts,
        "content_hash": content_hash(content) if content else "",
        "content": content or "",
        "is_edit": is_edit,
    }
    try:
        async with __import__("aiohttp").ClientSession() as sess:
            async with sess.post(f"{API_URL}/v1/ingest", json=payload) as r:
                if r.status >= 400:
                    print(f"ingest failed: {r.status}")
    except Exception as e:
        print(f"report error: {e}")


async def main():
    if not API_ID or not API_HASH:
        print("Set TELEGRAM_API_ID and TELEGRAM_API_HASH")
        return

    client = TelegramClient(SESSION_NAME, API_ID, API_HASH)

    async def on_new_message(event):
        chat = await event.get_chat()
        chat_id = str(getattr(chat, "id", event.chat_id))
        await report_message(
            chat_id, event.id, event.date.timestamp(), event.raw_text or "", False
        )
        await asyncio.sleep(random.uniform(0.5, 2.0))

    async def on_edit(event):
        chat_id = str(getattr(event.chat, "id", ""))
        await report_message(
            chat_id, event.id, event.date.timestamp(), event.raw_text or "", True
        )

    client.add_event_handler(on_new_message)
    client.add_event_handler(on_edit)

    await client.start()
    print("Mbot running. Session:", SESSION_NAME)
    await client.run_until_disconnected()


if __name__ == "__main__":
    asyncio.run(main())
