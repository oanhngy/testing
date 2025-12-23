"use client";

import React, { useEffect, useRef, useState } from "react";

type Kol = {
  KolID: number;
  UserProfileID: number;
  Language: string;
  Education: string;
  ExpectedSalary: number;
  ExpectedSalaryEnable: boolean;
  PortraitURL: string;
  Code: string;
  VerificationStatus: string;
  Enabled: boolean;
  Active: boolean;
};

type ApiResponse = {
  result: string;
  errorMessage: string;
  pageIndex: number;
  pageSize: number;
  totalCount: number;
  KolInformation: Kol[];
};

type Pos = "TOP" | "MIDDLE" | "BOTTOM";

export default function KolList() {
  const [data, setData] = useState<ApiResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const [position, setPosition] = useState<Pos>("TOP");
  const [scrollInfo, setScrollInfo] = useState({
    scrollTop: 0,
    clientHeight: 0,
    scrollHeight: 0,
  });

  const listRef = useRef<HTMLDivElement | null>(null);

  // Fetch API
  useEffect(() => {
    const run = async () => {
      try {
        const base =
          process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8081";

        const res = await fetch(`${base}/kols?pageIndex=1&pageSize=100`, {
          cache: "no-store",
        });
        const json: ApiResponse = await res.json();

        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        if (json.result !== "Success") throw new Error(json.errorMessage);

        setData(json);
      } catch (e: any) {
        setError(e?.message || "Error");
      } finally {
        setLoading(false);
      }
    };

    run();
  }, []);

  // Calculate position based on ACTUAL scroll
  const handleScroll = () => {
    const el = listRef.current;
    if (!el) return;

    const { scrollTop, scrollHeight, clientHeight } = el;

    setScrollInfo({ scrollTop, scrollHeight, clientHeight });

    // if content not overflow -> treat as TOP (no scroll)
    if (scrollHeight <= clientHeight + 1) {
      setPosition("TOP");
      return;
    }

    if (scrollTop <= 0) setPosition("TOP");
    else if (scrollTop + clientHeight >= scrollHeight - 2) setPosition("BOTTOM");
    else setPosition("MIDDLE");
  };

  // After data render, update scroll state once
  useEffect(() => {
    const t = setTimeout(() => handleScroll(), 0);
    return () => clearTimeout(t);
  }, [data, loading, error]);

  const scrollToTop = () => {
    const el = listRef.current;
    if (!el) return;

    el.scrollTo({ top: 0, behavior: "smooth" });
    // update based on real scroll after animation starts
    setTimeout(() => handleScroll(), 200);
  };

  const scrollToBottom = () => {
    const el = listRef.current;
    if (!el) return;

    // max scrollTop = scrollHeight - clientHeight
    const bottomTop = Math.max(0, el.scrollHeight - el.clientHeight);

    el.scrollTo({ top: bottomTop, behavior: "smooth" });
    setTimeout(() => handleScroll(), 200);
  };

  return (
    <div style={{ width: 900, margin: "40px auto", fontFamily: "Arial" }}>
      <h1 style={{ fontSize: 36, fontWeight: 800, marginBottom: 10 }}>
        KOL List
      </h1>
      <p style={{ marginBottom: 12, color: "#555" }}>
        Display data from Backend API: <code>/kols</code>
      </p>

      {!loading && data && (
        <p style={{ marginBottom: 12 }}>
          Total: <b>{data.totalCount}</b> | Page: <b>{data.pageIndex}</b> | Size:{" "}
          <b>{data.pageSize}</b>
        </p>
      )}

      <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 10 }}>
        <button onClick={scrollToTop}>⬆ Scroll Up (Top)</button>
        <button onClick={scrollToBottom}>⬇ Scroll Down (Bottom)</button>
        <span>
          📍 Position: <b>{position}</b>
        </span>
      </div>

      {/* DEBUG: to see clearly that scroll is changing */}
      <div style={{ marginBottom: 10, fontSize: 13, color: "#666" }}>
        scrollTop: <b>{Math.round(scrollInfo.scrollTop)}</b> | clientHeight:{" "}
        <b>{scrollInfo.clientHeight}</b> | scrollHeight:{" "}
        <b>{scrollInfo.scrollHeight}</b>
      </div>

      {/* ✅ MUST be a fixed-height scroll container */}
      <div
        ref={listRef}
        onScroll={handleScroll}
        style={{
          height: 500, // fixed height => 반드시 scroll 영역 생김
          overflowY: "auto",
          border: "1px solid #ddd",
          borderRadius: 10,
          padding: 12,
          background: "#fafafa",
        }}
      >
        {loading && <div>Loading...</div>}
        {error && <div style={{ color: "crimson" }}>{error}</div>}

        {!loading &&
          !error &&
          data?.KolInformation?.map((k) => (
            <div
              key={k.KolID}
              style={{
                background: "white",
                border: "1px solid #e5e5e5",
                borderRadius: 10,
                padding: 12,
                marginBottom: 10,
              }}
            >
              <div style={{ fontWeight: 700 }}>
                #{k.KolID} {k.Code} {k.Language} {k.VerificationStatus}
              </div>
              <div>{k.Education}</div>
              <div>
                Expected Salary: <b>{k.ExpectedSalary}</b>{" "}
                {k.ExpectedSalaryEnable ? "(Enabled)" : "(Disabled)"}
              </div>
              <div>Available: {k.Active && k.Enabled ? "YES" : "NO"}</div>
            </div>
          ))}
      </div>
    </div>
  );
}
