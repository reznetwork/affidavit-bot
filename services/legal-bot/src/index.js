import { Telegraf } from "telegraf";

const GENESIS_AFFIDAVIT = `📜 **Genesis Affidavit**\n\nBy participating in this chat, you consent to the archival of all messages for legal and compliance purposes. Messages are cryptographically hashed and anchored to an immutable ledger. What is written is anchored. What is anchored is truth.`;

const bot = new Telegraf(process.env.BOT_TOKEN || "");
const API_URL = process.env.API_URL || "http://localhost:3000";

bot.on("my_chat_member", async (ctx) => {
  if (ctx.myChatMember.new_chat_member?.status === "member") {
    await ctx.replyWithMarkdown(GENESIS_AFFIDAVIT);
  }
});

bot.on("message", async (ctx) => {
  const msg = ctx.message;
  const chatId = String(ctx.chat.id);
  const tenantId = process.env.TENANT_ID || "default";

  try {
    const body = {
      tenant_id: tenantId,
      chat_id: chatId,
      message_id: msg.message_id,
      timestamp: msg.date,
      content: msg.text || "",
      raw: JSON.stringify(msg),
    };

    const res = await fetch(`${API_URL}/v1/ingest`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });

    if (!res.ok) {
      console.error("Ingest failed:", await res.text());
    }
  } catch (err) {
    console.error("Ingest error:", err);
  }
});

bot.on("edited_message", async (ctx) => {
  const msg = ctx.editedMessage;
  const chatId = String(ctx.chat.id);
  const tenantId = process.env.TENANT_ID || "default";

  try {
    const body = {
      tenant_id: tenantId,
      chat_id: chatId,
      message_id: msg.message_id,
      timestamp: msg.edit_date || msg.date,
      content: msg.text || "",
      raw: JSON.stringify(msg),
      is_edit: true,
    };

    await fetch(`${API_URL}/v1/ingest`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
  } catch (err) {
    console.error("Ingest edit error:", err);
  }
});

bot.launch();

process.once("SIGINT", () => bot.stop("SIGINT"));
process.once("SIGTERM", () => bot.stop("SIGTERM"));
