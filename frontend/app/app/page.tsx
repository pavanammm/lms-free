export const dynamic = "force-dynamic";

async function getCourses() {
  const base = process.env.NEXT_PUBLIC_SITE_URL || "http://localhost:3000";
  const r = await fetch(`${base}/api/courses`, { cache: "no-store" });
  return r.json();
}

export default async function AppPage() {
  const courses = await getCourses();
  return (
    <main className="mx-auto max-w-3xl p-6">
      <h1 className="text-2xl font-bold">Courses</h1>

      <form className="mt-4 flex gap-2" action="/app/new" method="post">
        <input name="title" placeholder="Course title" className="border p-2 flex-1" required />
        <input name="desc" placeholder="Short description" className="border p-2 flex-1" />
        <button className="bg-black text-white px-4 py-2">Add</button>
      </form>

      <ul className="mt-6 space-y-2">
        {Array.isArray(courses) && courses.length > 0 ? (
          courses.map((c: any) => (
            <li key={c.id} className="rounded border p-3">
              <div className="font-medium">{c.title}</div>
              <div className="text-sm text-gray-600">{c.desc}</div>
            </li>
          ))
        ) : (
          <li className="text-gray-500">No courses yet.</li>
        )}
      </ul>
    </main>
  );
}
