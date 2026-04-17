"use client";

import { useEffect, useRef, useState } from "react";
import { api } from "@/lib/api";
import { useAuth } from "@/providers/AuthProvider";
import { X, Loader2 } from "lucide-react";

interface Props {
  onClose: () => void;
}

export function WorkloadSummary({ onClose }: Props) {
  const { token } = useAuth();
  const [text, setText] = useState("");
  const [done, setDone] = useState(false);
  const [error, setError] = useState("");
  const sourceRef = useRef<EventSource | null>(null);

  useEffect(() => {
    const es = api.llm.summaryStream(token);
    sourceRef.current = es;

    es.onmessage = (e) => {
      if (e.data === "[DONE]") {
        setDone(true);
        es.close();
        return;
      }
      try {
        const chunk: string = JSON.parse(e.data);
        setText((prev) => prev + chunk);
      } catch {
        // ignore parse errors for partial chunks
      }
    };

    es.onerror = () => {
      setError("Lost connection to server. Make sure Ollama is running.");
      setDone(true);
      es.close();
    };

    return () => {
      es.close();
    };
  }, []);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/40 backdrop-blur-sm">
      <div className="card w-full max-w-lg p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-gray-900">Workload Summary</h2>
          <button onClick={onClose} className="btn-ghost p-1.5" aria-label="Close">
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="min-h-[120px] text-sm text-gray-700 leading-relaxed whitespace-pre-wrap">
          {error ? (
            <p className="text-red-600">{error}</p>
          ) : (
            <>
              {text}
              {!done && (
                <span className="inline-flex items-center gap-1 text-gray-400 ml-1">
                  <Loader2 className="w-3.5 h-3.5 animate-spin" />
                  thinking…
                </span>
              )}
            </>
          )}
        </div>

        <div className="flex justify-end mt-4">
          <button onClick={onClose} className="btn-secondary">
            Close
          </button>
        </div>
      </div>
    </div>
  );
}
