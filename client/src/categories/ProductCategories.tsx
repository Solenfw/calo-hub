"use client";

import { useEffect, useRef, useState } from "react";
import { ChevronDown, ChevronRight, Download, Layers, Package, Search } from "lucide-react";
import { cn } from "@/lib/utils";
import { saveBlob, saveWorkbook } from "@/lib/download";
import { downloadProductSetPdf, getProductSet, listCategories } from "@/categories/categoryHandlers";
import { buildSetWorkbook, filterCategories, localized, setFileStem } from "@/categories/productSetView";
import type { DescriptionLanguage, ProductCategoryResponse, ProductSetResponse } from "@/types";

type ExportChoice = "pdf-en" | "pdf-vi" | "xlsx";

export function ProductCategories() {
  const [categories, setCategories] = useState<ProductCategoryResponse[] | null>(null);
  const [expanded, setExpanded] = useState<Set<number>>(new Set());
  const [query, setQuery] = useState("");
  const [lang, setLang] = useState<DescriptionLanguage>("en");
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [setsById, setSetsById] = useState<Record<number, ProductSetResponse>>({});
  const [loadingSet, setLoadingSet] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const previewRef = useRef<HTMLElement | null>(null);

  useEffect(() => {
    listCategories()
      .then((list) => {
        setCategories(list);
        // Open the first category so the page does not start empty.
        if (list[0]) {
          setExpanded(new Set([list[0].id]));
        }
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Categories could not be loaded."));
  }, []);

  const visible = categories ? filterCategories(categories, query) : [];
  const searching = query.trim() !== "";
  const selected = selectedId != null ? setsById[selectedId] : undefined;
  const totalSets = categories?.reduce((n, c) => n + c.sets.length, 0) ?? 0;

  const toggleCategory = (id: number) => {
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  };

  const selectSet = async (id: number) => {
    setSelectedId(id);
    setError(null);
    // On narrow screens the preview sits below the list; bring it into view.
    if (window.matchMedia("(max-width: 1023px)").matches) {
      requestAnimationFrame(() => previewRef.current?.scrollIntoView({ behavior: "smooth", block: "start" }));
    }
    if (setsById[id]) {
      return;
    }
    setLoadingSet(true);
    try {
      const set = await getProductSet(id);
      setSetsById((prev) => ({ ...prev, [id]: set }));
    } catch (err) {
      setError(err instanceof Error ? err.message : "The set could not be loaded.");
    } finally {
      setLoadingSet(false);
    }
  };

  const handleExport = async (set: ProductSetResponse, choice: ExportChoice) => {
    setExporting(true);
    setError(null);
    try {
      if (choice === "xlsx") {
        saveWorkbook(buildSetWorkbook(set), `${setFileStem(set)}.xlsx`);
      } else {
        const pdfLang = choice === "pdf-vi" ? "vi" : "en";
        saveBlob(await downloadProductSetPdf(set.id, pdfLang), `${setFileStem(set)}_${pdfLang}.pdf`);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "The set could not be downloaded.");
    } finally {
      setExporting(false);
    }
  };

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <section className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
        <div>
          <p className="text-xs font-bold tracking-[0.16em] uppercase text-primary">KLS Martin sets</p>
          <h1 className="mt-2 text-3xl font-extrabold text-on-surface">Product Categories</h1>
          {categories ? (
            <p className="mt-1 text-sm text-on-surface-variant">
              {categories.length} categories · {totalSets} sets
            </p>
          ) : null}
        </div>
        <LanguageToggle value={lang} onChange={setLang} />
      </section>

      {error ? <p role="alert" className="text-sm text-error">{error}</p> : null}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-[24rem_minmax(0,1fr)] lg:items-start">
        <aside className="bg-surface-container-lowest rounded-xl ambient-shadow overflow-hidden lg:sticky lg:top-24">
          <div className="p-4 border-b border-outline-variant/30">
            <div className="relative">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-outline-variant" />
              <input
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Search sets by name or code"
                aria-label="Search sets"
                className="w-full rounded-lg bg-surface-container-high py-2.5 pl-9 pr-3 text-sm text-on-surface outline-none placeholder:text-outline-variant focus:ring-2 focus:ring-primary/20"
              />
            </div>
          </div>

          <nav aria-label="Categories" className="max-h-[calc(100vh-16rem)] overflow-y-auto p-2">
            {categories == null ? (
              <p className="p-4 text-sm text-on-surface-variant">Loading categories...</p>
            ) : visible.length === 0 ? (
              <p className="p-4 text-sm text-on-surface-variant">
                {searching ? `No sets match "${query.trim()}".` : "No categories yet."}
              </p>
            ) : (
              visible.map((category) => {
                const open = searching || expanded.has(category.id);
                return (
                  <div key={category.id} className="mb-1">
                    <button
                      type="button"
                      onClick={() => toggleCategory(category.id)}
                      aria-expanded={open}
                      disabled={searching}
                      className="flex w-full cursor-pointer items-center gap-2 rounded-lg px-3 py-2.5 text-left hover:bg-surface-container-low disabled:cursor-default"
                    >
                      {open ? <ChevronDown className="h-4 w-4 shrink-0 text-outline" /> : <ChevronRight className="h-4 w-4 shrink-0 text-outline" />}
                      <span className="w-5 shrink-0 text-xs font-bold text-primary">{category.label}</span>
                      <span className="flex-1 text-sm font-bold text-on-surface">{localized(category, lang)}</span>
                      <span className="rounded-full bg-surface-container-high px-2 py-0.5 text-[10px] font-bold text-on-surface-variant">
                        {category.sets.length}
                      </span>
                    </button>

                    {open ? (
                      <ul className="mb-2 ml-6 border-l border-outline-variant/40 pl-2">
                        {category.sets.map((set) => {
                          const active = set.id === selectedId;
                          return (
                            <li key={set.id}>
                              <button
                                type="button"
                                onClick={() => void selectSet(set.id)}
                                aria-current={active ? "true" : undefined}
                                className={cn(
                                  "flex w-full cursor-pointer gap-2 rounded-lg px-3 py-2 text-left text-sm transition-colors",
                                  active ? "bg-primary-container/40 text-primary" : "text-on-surface hover:bg-surface-container-low",
                                )}
                              >
                                <span className="w-6 shrink-0 text-xs font-bold text-outline">{set.label}</span>
                                <span className="flex-1">
                                  <span className={cn("block leading-snug", active && "font-bold")}>{localized(set, lang)}</span>
                                  <span className="block text-[11px] text-on-surface-variant">
                                    {set.code ? `${set.code} · ` : ""}
                                    {set.item_count} items
                                  </span>
                                </span>
                              </button>
                            </li>
                          );
                        })}
                      </ul>
                    ) : null}
                  </div>
                );
              })
            )}
          </nav>
        </aside>

        <section ref={previewRef} className="bg-surface-container-lowest rounded-xl ambient-shadow p-6 scroll-mt-24">
          {selectedId == null ? (
            <EmptyPreview />
          ) : !selected ? (
            <p className="py-16 text-center text-on-surface-variant">{loadingSet ? "Loading set..." : "This set could not be loaded."}</p>
          ) : (
            <SetPreview set={selected} lang={lang} exporting={exporting} onExport={(choice) => void handleExport(selected, choice)} />
          )}
        </section>
      </div>
    </div>
  );
}

function LanguageToggle({ value, onChange }: { value: DescriptionLanguage; onChange: (lang: DescriptionLanguage) => void }) {
  return (
    <div role="group" aria-label="Description language" className="inline-flex rounded-lg bg-surface-container-high p-1">
      {(["en", "vi"] as const).map((lang) => (
        <button
          key={lang}
          type="button"
          onClick={() => onChange(lang)}
          aria-pressed={value === lang}
          className={cn(
            "cursor-pointer rounded-md px-3 py-1.5 text-xs font-bold transition-colors",
            value === lang ? "bg-surface-container-lowest text-primary shadow-sm" : "text-on-surface-variant hover:text-on-surface",
          )}
        >
          {lang === "en" ? "English" : "Tiếng Việt"}
        </button>
      ))}
    </div>
  );
}

function EmptyPreview() {
  return (
    <div className="flex flex-col items-center gap-3 py-20 text-center text-on-surface-variant">
      <div className="flex h-14 w-14 items-center justify-center rounded-full bg-surface-container">
        <Layers className="h-6 w-6 text-outline" />
      </div>
      <p className="text-sm">Choose a set to see its instruments.</p>
    </div>
  );
}

function SetPreview({
  set,
  lang,
  exporting,
  onExport,
}: {
  set: ProductSetResponse;
  lang: DescriptionLanguage;
  exporting: boolean;
  onExport: (choice: ExportChoice) => void;
}) {
  const units = set.items.reduce((n, item) => n + item.quantity, 0);

  return (
    <>
      <div className="mb-6 flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div className="min-w-0">
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-primary">
            {set.category.label} · {localized(set.category, lang)}
          </p>
          <h2 className="mt-1 text-2xl font-bold text-on-surface">
            <span className="text-outline">{set.label}.</span> {localized(set, lang)}
          </h2>
          <p className="mt-1 text-sm text-on-surface-variant">
            {set.code ? <span className="font-mono">{set.code}</span> : "No set code"} · {set.items.length} items · {units} units
          </p>
        </div>

        <div className="relative shrink-0">
          <Download className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-on-primary" />
          <select
            aria-label={`Download ${set.name_en}`}
            value=""
            disabled={exporting}
            onChange={(event) => onExport(event.target.value as ExportChoice)}
            className="cursor-pointer appearance-none rounded-lg bg-primary py-2.5 pl-9 pr-4 text-sm font-bold text-on-primary disabled:cursor-wait disabled:opacity-60"
          >
            <option value="" disabled>
              {exporting ? "Preparing..." : "Download"}
            </option>
            <option value="pdf-en">PDF – English</option>
            <option value="pdf-vi">PDF – Tiếng Việt</option>
            <option value="xlsx">Excel (.xlsx)</option>
          </select>
        </div>
      </div>

      <div className="overflow-x-auto rounded-xl border border-outline-variant/70">
        <table className="w-full border-collapse text-left text-sm text-on-surface">
          <thead className="bg-surface-container-high text-xs uppercase tracking-[0.12em] text-on-surface-variant">
            <tr>
              <th className="w-12 px-3 py-2">No.</th>
              <th className="px-3 py-2">Code</th>
              <th className="px-3 py-2">Description</th>
              <th className="w-14 px-3 py-2 text-right">Qty</th>
            </tr>
          </thead>
          <tbody>
            {set.items.length === 0 ? (
              <tr>
                <td colSpan={4} className="px-3 py-8 text-center text-on-surface-variant">
                  <Package className="mx-auto mb-2 h-5 w-5" />
                  This set has no items.
                </td>
              </tr>
            ) : (
              set.items.map((item, index) => (
                <tr key={item.code} className="border-t border-outline-variant/50 align-top">
                  <td className="px-3 py-2 text-on-surface-variant">{index + 1}</td>
                  <td className="whitespace-nowrap px-3 py-2 font-mono">{item.code}</td>
                  <td className="px-3 py-2">{localized(item, lang)}</td>
                  <td className="px-3 py-2 text-right font-bold">{item.quantity}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </>
  );
}
