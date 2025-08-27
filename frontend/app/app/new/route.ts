import { NextResponse } from "next/server";

const API = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function POST(req: Request) {
  const form = await req.formData();
  const payload = {
    title: form.get("title"),
    desc: form.get("desc"),
  };
  const r = await fetch(`${API}/api/courses`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!r.ok) {
    const text = await r.text();
    return new NextResponse(text || "Failed", { status: r.status });
  }
  return NextResponse.redirect(new URL("/app", req.url));
}
