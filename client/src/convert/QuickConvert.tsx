"use client";

import { useEffect, useState, type FormEvent } from "react";
import { ArrowRight, Check, Copy, Download, List, RefreshCw, Search } from "lucide-react";
import { cn } from "@/lib/utils";
import { saveWorkbook } from "@/lib/download";
import { convertCodes, listBrands } from "@/convert/convertHandlers";
import {
  MAX_CONVERT_CODES,
  brandName,
  buildConversionWorkbook,
  countByStatus,
  parseCodes,
  productDescription,
  statusLabel,
} from "@/convert/conversionResults";
import type { BrandResponse, ConversionResult, ConversionStatus, ConvertResponse, ProductResponse } from "@/types";

type Mode = "single" | "bulk";

const STATUS_STYLES: Record<ConversionStatus, string> = {
  converted: "bg-primary-container/40 text-primary",
  no_match: "bg-error-container/30 text-on-error-container",
  same_brand: "bg-surface-container-high text-on-surface-variant",
  not_found: "bg-surface-container-high text-on-surface-variant",
};

export function QuickConvert() {
  const [brands, setBrands] = useState<BrandResponse[]>([]);
  const [target, setTarget] = useState("");
  const [mode, setMode] = useState<Mode>("single");
  const [singleCode, setSingleCode] = useState("");
  const [bulkText, setBulkText] = useState("");
  const [response, setResponse] = useState<ConvertResponse | null>(null);
  const [converting, setConverting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    listBrands()
      .then((list) => {
        setBrands(list);
        setTarget((current) => current || list[0]?.code || "");
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Brands could not be loaded."));
  }, []);

  const bulkCodes = parseCodes(bulkText);
  const codes = mode === "single" ? parseCodes(singleCode).slice(0, 1) : bulkCodes;

  const handleConvert = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (codes.length === 0 || !target) {
      return;
    }
    if (codes.length > MAX_CONVERT_CODES) {
      setError(`Paste at most ${MAX_CONVERT_CODES} codes at a time.`);
      return;
    }
    setConverting(true);
    setError(null);
    try {
      setResponse(await convertCodes(codes, target));
    } catch (err) {
      setResponse(null);
      setError(err instanceof Error ? err.message : "The codes could not be converted.");
    } finally {
      setConverting(false);
    }
  };

  const switchMode = (next: Mode) => {
    setMode(next);
    setResponse(null);
    setError(null);
  };

  return (
    <div className="max-w-5xl mx-auto">
      <section className="mb-10 text-center">
        <h2 className="text-4xl font-extrabold text-on-surface tracking-tight mb-3">Quick Convert</h2>
        <p className="text-on-surface-variant max-w-lg mx-auto">
          Find the equivalent product code in another brand. The source brand is detected from each code.
        </p>
      </section>

      <form onSubmit={(event) => void handleConvert(event)} className="bg-surface-container-lowest rounded-xl p-8 ambient-shadow mb-8">
        <div className="mb-6 flex gap-2" role="tablist" aria-label="Conversion mode">
          <ModeTab active={mode === "single"} onClick={() => switchMode("single")} icon={<Search className="h-4 w-4" />} label="Single code" />
          <ModeTab active={mode === "bulk"} onClick={() => switchMode("bulk")} icon={<List className="h-4 w-4" />} label="Bulk" />
        </div>

        <div className="grid grid-cols-1 gap-6 md:grid-cols-[1fr_16rem]">
          <div className="space-y-2">
            <label htmlFor="convert-codes" className="text-xs font-bold uppercase tracking-widest text-outline pl-1">
              {mode === "single" ? "Product code" : "Product codes"}
            </label>
            {mode === "single" ? (
              <input
                id="convert-codes"
                value={singleCode}
                onChange={(event) => setSingleCode(event.target.value)}
                placeholder="e.g. 10-002-01-07 or BA503R"
                autoComplete="off"
                className="w-full text-xl font-medium bg-surface-container-high rounded-lg py-4 px-5 outline-none border-b-2 border-transparent focus:border-primary placeholder:text-outline/50 text-on-surface"
              />
            ) : (
              <>
                <textarea
                  id="convert-codes"
                  value={bulkText}
                  onChange={(event) => setBulkText(event.target.value)}
                  placeholder={"Paste codes: one per line, or separated by commas or spaces.\n10-002-01-07\nBA503R"}
                  rows={8}
                  className="w-full font-mono text-sm bg-surface-container-high rounded-lg py-3 px-4 outline-none border-b-2 border-transparent focus:border-primary placeholder:text-outline/50 text-on-surface"
                />
                <p className={cn("pl-1 text-xs", bulkCodes.length > MAX_CONVERT_CODES ? "text-error" : "text-on-surface-variant")}>
                  {bulkCodes.length} code{bulkCodes.length === 1 ? "" : "s"} (max {MAX_CONVERT_CODES})
                </p>
              </>
            )}
          </div>

          <div className="space-y-2">
            <label htmlFor="convert-target" className="text-xs font-bold uppercase tracking-widest text-outline pl-1">
              Convert to
            </label>
            <select
              id="convert-target"
              value={target}
              onChange={(event) => setTarget(event.target.value)}
              disabled={brands.length === 0}
              className="w-full bg-surface-container-high rounded-lg py-4 px-4 text-on-surface outline-none focus:ring-2 focus:ring-primary/20"
            >
              {brands.map((brand) => (
                <option key={brand.code} value={brand.code}>
                  {brand.name}
                </option>
              ))}
            </select>
          </div>
        </div>

        {error ? <p role="alert" className="mt-4 text-sm text-error">{error}</p> : null}

        <div className="mt-8 flex justify-center">
          <button
            type="submit"
            disabled={converting || codes.length === 0 || !target}
            className="cursor-pointer bg-linear-to-br from-primary to-primary-dim text-on-primary px-12 py-4 rounded-lg font-bold text-lg shadow-lg hover:-translate-y-0.5 active:scale-95 transition-all flex items-center gap-3 disabled:cursor-not-allowed disabled:opacity-60 disabled:hover:translate-y-0"
          >
            <RefreshCw className={cn("w-5 h-5", converting && "animate-spin")} />
            {converting ? "Converting..." : "Convert"}
          </button>
        </div>
      </form>

      {response && mode === "single" && response.results[0] ? (
        <SingleResult result={response.results[0]} targetName={response.to.name} brands={brands} />
      ) : null}
      {response && mode === "bulk" ? <BulkResults response={response} brands={brands} /> : null}
    </div>
  );
}

function ModeTab({ active, onClick, icon, label }: { active: boolean; onClick: () => void; icon: React.ReactNode; label: string }) {
  return (
    <button
      type="button"
      role="tab"
      aria-selected={active}
      onClick={onClick}
      className={cn(
        "cursor-pointer flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-bold transition-colors",
        active ? "bg-primary text-on-primary" : "text-on-surface-variant hover:bg-surface-container-high",
      )}
    >
      {icon}
      {label}
    </button>
  );
}

function SingleResult({ result, targetName, brands }: { result: ConversionResult; targetName: string; brands: BrandResponse[] }) {
  if (!result.source) {
    return <Notice>{result.input} is not in the catalog.</Notice>;
  }

  return (
    <div className="grid grid-cols-1 gap-6 md:grid-cols-[1fr_auto_1fr] md:items-start">
      <ProductCard label={`From ${brandName(brands, result.source.brand)}`} product={result.source} />
      <ArrowRight className="hidden md:block mt-16 h-6 w-6 text-outline" />
      <div className="space-y-4">
        {result.status === "converted" ? (
          result.matches.map((match) => <ProductCard key={match.code} label={targetName} product={match} highlight />)
        ) : (
          <Notice>
            {result.status === "same_brand"
              ? `${result.input} is already a ${targetName} code.`
              : `No ${targetName} equivalent is on record for ${result.input}.`}
          </Notice>
        )}
      </div>
    </div>
  );
}

function ProductCard({ label, product, highlight = false }: { label: string; product: ProductResponse; highlight?: boolean }) {
  return (
    <div className={cn("rounded-xl p-6 ambient-shadow", highlight ? "bg-surface-container-lowest border border-primary/20" : "bg-surface-container-low")}>
      <span className="text-[10px] font-bold uppercase tracking-widest text-primary">{label}</span>
      <div className="mt-1 flex items-center gap-2">
        <h3 className="text-2xl font-bold text-on-surface">{product.code}</h3>
        <CopyButton value={product.code} />
      </div>
      <p className="mt-2 text-sm leading-relaxed text-on-surface-variant">{productDescription(product)}</p>
    </div>
  );
}

function BulkResults({ response, brands }: { response: ConvertResponse; brands: BrandResponse[] }) {
  const counts = countByStatus(response.results);
  const targetName = response.to.name;

  return (
    <section className="bg-surface-container-lowest rounded-xl p-6 ambient-shadow">
      <div className="mb-4 flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
        <div className="flex flex-wrap gap-2 text-xs font-bold">
          {(Object.keys(counts) as ConversionStatus[])
            .filter((status) => counts[status] > 0)
            .map((status) => (
              <span key={status} className={cn("rounded-full px-3 py-1", STATUS_STYLES[status])}>
                {statusLabel(status, targetName)}: {counts[status]}
              </span>
            ))}
        </div>
        <button
          type="button"
          onClick={() => saveWorkbook(buildConversionWorkbook(response, brands), `conversion-to-${response.to.code}.xlsx`)}
          className="cursor-pointer flex items-center gap-2 rounded-lg border border-outline-variant px-4 py-2 text-sm font-bold text-on-surface"
        >
          <Download className="h-4 w-4" />
          Download .xlsx
        </button>
      </div>

      <div className="overflow-x-auto rounded-xl border border-outline-variant/70">
        <table className="w-full border-collapse text-left text-sm text-on-surface">
          <thead className="bg-surface-container-high text-xs uppercase tracking-[0.12em] text-on-surface-variant">
            <tr>
              <th className="px-3 py-2">Code</th>
              <th className="px-3 py-2">From</th>
              <th className="px-3 py-2">{targetName}</th>
              <th className="px-3 py-2">Description</th>
              <th className="px-3 py-2">Status</th>
            </tr>
          </thead>
          <tbody>
            {response.results.map((result) => (
              <tr key={result.input} className="border-t border-outline-variant/50 align-top">
                <td className="px-3 py-2 font-mono">{result.input}</td>
                <td className="px-3 py-2 text-on-surface-variant">{result.source ? brandName(brands, result.source.brand) : "—"}</td>
                <td className="px-3 py-2 font-mono font-bold">
                  {result.matches.length > 0 ? result.matches.map((match) => <div key={match.code}>{match.code}</div>) : "—"}
                </td>
                <td className="px-3 py-2 text-on-surface-variant">
                  {result.matches.length > 0
                    ? result.matches.map((match) => <div key={match.code}>{productDescription(match)}</div>)
                    : result.source
                      ? productDescription(result.source)
                      : ""}
                </td>
                <td className="px-3 py-2">
                  <span className={cn("whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-bold", STATUS_STYLES[result.status])}>
                    {statusLabel(result.status, targetName)}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function Notice({ children }: { children: React.ReactNode }) {
  return <div className="rounded-xl bg-surface-container-low p-6 text-center text-on-surface-variant">{children}</div>;
}

function CopyButton({ value }: { value: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <button
      type="button"
      title="Copy code"
      aria-label={`Copy ${value}`}
      onClick={() => {
        void navigator.clipboard.writeText(value);
        setCopied(true);
        setTimeout(() => setCopied(false), 1500);
      }}
      className="cursor-pointer rounded p-1.5 text-outline-variant transition-colors hover:bg-surface-variant hover:text-on-surface"
    >
      {copied ? <Check size={16} className="text-green-500" /> : <Copy size={16} />}
    </button>
  );
}
