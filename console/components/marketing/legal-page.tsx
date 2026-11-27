import Link from "next/link";
import Image from "next/image";

type Section = { title: string; paragraphs?: string[]; bullets?: string[] };
export function LegalPage({ title, updated, intro, sections, note }: {
  title: string; updated: string; intro: string; sections: Section[]; note?: string;
}) {
  return (
    <main className="min-h-screen bg-[#070c0b] text-white">
      <header className="mx-auto flex max-w-4xl items-center justify-between px-5 py-6">
        <Link href="/" className="flex items-center gap-3 text-sm font-semibold">
          <Image src="/brand/mark.svg" alt="" width={36} height={36} />
          <span>momken<span className="text-emerald-300">.</span>phone</span>
        </Link>
        <Link href="/" className="text-sm text-emerald-200 hover:text-emerald-100">Home / الرئيسية</Link>
      </header>
      <article className="mx-auto max-w-4xl px-5 pb-24 pt-10">
        <p className="text-xs font-semibold tracking-[.18em] text-emerald-300">MOMKEN PHONE AGENT</p>
        <h1 className="mt-4 text-3xl font-semibold sm:text-5xl">{title}</h1>
        <p className="mt-4 text-sm text-white/45">{updated}</p>
        <p className="mt-8 rounded-2xl border border-emerald-300/15 bg-emerald-300/[0.04] p-5 text-sm leading-8 text-white/80">{intro}</p>
        <div className="mt-10 space-y-9">
          {sections.map((section) => (
            <section key={section.title}>
              <h2 className="text-xl font-semibold text-emerald-100">{section.title}</h2>
              {section.paragraphs?.map((paragraph) => <p key={paragraph} className="mt-3 text-sm leading-8 text-white/65">{paragraph}</p>)}
              {section.bullets && <ul className="mt-3 list-disc space-y-2 ps-6 text-sm leading-7 text-white/65">{section.bullets.map((item) => <li key={item}>{item}</li>)}</ul>}
            </section>
          ))}
        </div>
        {note && <p className="mt-12 border-t border-white/10 pt-6 text-xs leading-7 text-amber-100/70">{note}</p>}
      </article>
      <footer className="border-t border-white/10 px-5 py-7 text-center text-xs text-white/45">
        <Link href="/privacy" className="mx-3 hover:text-white">Privacy / الخصوصية</Link>
        <Link href="/terms" className="mx-3 hover:text-white">Terms / الشروط</Link>
        <Link href="/support" className="mx-3 hover:text-white">Support / الدعم</Link>
      </footer>
    </main>
  );
}
