import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, Tag } from "lucide-react";
import { partners } from "@/lib/partners";
import { PRODUCT_NAME } from "@/lib/product";

// Where a partner offer's "See the offer" link lands: the offer and its code.
// No session needed; it opens in a new tab.
export default function PartnerPage({ params }: PageProps<"/partners/[slug]">) {
  return (
    <main className="mx-auto flex w-full max-w-lg flex-1 flex-col justify-center gap-6 px-4 py-10">
      <p className="text-[15px] font-semibold tracking-tight">{PRODUCT_NAME}</p>
      <Suspense fallback={<div className="h-64 animate-pulse rounded-2xl bg-muted" aria-busy />}>
        <Offer params={params} />
      </Suspense>
    </main>
  );
}

async function Offer({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const p = partners[slug];
  if (!p) notFound();
  return (
    <>
      <section className="rounded-2xl border border-border bg-card p-6">
        <p className="text-caption font-medium tracking-wide text-muted-foreground">Partner offer · {p.name}</p>
        <h1 className="mt-2 text-headline text-balance">{p.offer}</h1>
        <p className="mt-2 text-body text-muted-foreground">{p.detail}</p>
        <div className="mt-6 flex items-center gap-3 rounded-xl bg-muted px-4 py-3">
          <Tag className="size-4.5 shrink-0 text-muted-foreground" aria-hidden />
          <span className="text-label text-muted-foreground">Your code</span>
          <span className="ml-auto font-mono text-label font-semibold tracking-wide">{p.code}</span>
        </div>
        <p className="mt-3 text-caption text-muted-foreground">{p.terms} Partners never see your family&apos;s data.</p>
      </section>
      <Link href="/family" className="inline-flex min-h-11 items-center gap-2 text-label text-muted-foreground transition-colors duration-150 hover:text-foreground">
        <ArrowLeft className="size-4.5" aria-hidden />
        Back to your family
      </Link>
    </>
  );
}
