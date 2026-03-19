import { useState } from "react";
import { Copy, Link as LinkIcon, Loader2 } from "lucide-react";
import { shortenUrl } from "@/services/api";
import toast from "react-hot-toast";
import axios from "axios";

interface ShortenResponse {
  short_code: string;
  short_url: string;
  original_url: string;
}

export default function Home() {
  const [longUrl, setLongUrl] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [result, setResult] = useState<ShortenResponse | null>(null);

  const handleShorten = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!longUrl.trim()) {
      toast.error("Please enter a URL");
      return;
    }

    setIsLoading(true);
    setResult(null);

    try {
      const response = await shortenUrl(longUrl);
      setResult(response.data);
      toast.success("URL shortened successfully!");
    } catch (error: unknown) {
      let message = "Failed to shorten URL";

      if (axios.isAxiosError(error)) {
        if (error.code === "ERR_NETWORK") {
          message =
            "Cannot connect to backend. Is the Go server running on http://localhost:8080 ?";
        } else if (error.response?.data?.error) {
          // Backend returned an error message (like "Invalid URL")
          message = error.response.data.error;
        } else if (error.response?.status) {
          message = `Server error (${error.response.status})`;
        } else {
          message = error.message;
        }
      } else if (error instanceof Error) {
        message = error.message;
      }

      console.error("Shorten error:", error); // Keep this for debugging
      toast.error(message);
    } finally {
      setIsLoading(false);
    }
  };

  const copyToClipboard = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      toast.success("Copied to clipboard!");
    } catch {
      toast.error("Failed to copy");
    }
  };

  return (
    <div className="max-w-2xl mx-auto pt-12">
      <div className="text-center mb-12">
        <h1 className="text-5xl font-bold tracking-tight text-heading mb-4">
          Shorten your links
        </h1>
        <p className="text-lg text-paragraph max-w-md mx-auto">
          Fast, free, and reliable URL shortener built with Go
        </p>
      </div>

      {/* Shorten Form */}
      <form onSubmit={handleShorten} className="mb-12">
        <div className="relative">
          <div className="absolute left-5 top-1/2 -translate-y-1/2 text-paragraph">
            <LinkIcon className="w-5 h-5" />
          </div>

          <input
            type="url"
            value={longUrl}
            onChange={(e) => setLongUrl(e.target.value)}
            placeholder="Paste your long URL here..."
            className="w-full pl-14 pr-6 py-5 bg-surface border border-border 
                       rounded-3xl text-lg focus-ring placeholder:text-paragraph/60"
            disabled={isLoading}
          />
        </div>

        <button
          type="submit"
          disabled={isLoading || !longUrl.trim()}
          className="mt-4 w-full py-5 bg-button hover:bg-button/90 
                     disabled:bg-button/70 text-button-text font-semibold 
                     text-lg rounded-3xl transition-all flex items-center 
                     justify-center gap-3 focus-ring"
        >
          {isLoading ? (
            <>
              <Loader2 className="w-5 h-5 animate-spin" />
              Shortening...
            </>
          ) : (
            "Shorten URL"
          )}
        </button>
      </form>

      {/* Result */}
      {result && (
        <div className="bg-surface border border-border rounded-3xl p-8">
          <p className="text-paragraph text-sm mb-3">
            Your shortened link is ready
          </p>

          <div className="flex items-center gap-4 bg-background p-4 rounded-2xl mb-6">
            <code className="font-mono text-lg text-heading flex-1 break-all">
              {result.short_url}
            </code>

            <button
              onClick={() => copyToClipboard(result.short_url)}
              className="p-3 bg-surface hover:bg-border rounded-xl transition-colors"
            >
              <Copy className="w-5 h-5 text-button" />
            </button>
          </div>

          <div className="text-xs text-paragraph">
            Original:{" "}
            <span className="text-heading break-all">
              {result.original_url}
            </span>
          </div>
        </div>
      )}
    </div>
  );
}
