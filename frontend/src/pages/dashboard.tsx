import { useEffect, useState } from "react";
import { Copy, ExternalLink, RefreshCw } from "lucide-react";
import { getStats } from "@/services/api";
import toast from "react-hot-toast";
import type { ShortenResponse } from "@/services/types";
import axios from "axios";

interface LinkWithStats extends ShortenResponse {
  click_count: number;
  created_at: string;
  last_visited: string | null;
  expires_at: string | null;
}

export default function Dashboard() {
  const [links, setLinks] = useState<LinkWithStats[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);

  const fetchLinks = async () => {
    setIsLoading(true);
    try {
      // For now, we'll use localStorage to show previously shortened links
      // Later we can add a backend endpoint to fetch all user's links
      const savedLinks = JSON.parse(localStorage.getItem("myLinks") || "[]");

      const linksWithStats = await Promise.all(
        savedLinks.map(async (shortCode: string) => {
          try {
            const res = await getStats(shortCode);
            return { ...res.data, short_code: shortCode };
          } catch {
            return null;
          }
        }),
      );

      setLinks(linksWithStats.filter(Boolean) as LinkWithStats[]);
    } catch (error: unknown) {
      let message = "Failed to load your links";

      if (axios.isAxiosError(error)) {
        if (error.code === "ERR_NETWORK") {
          message =
            "Cannot connect to backend. Is the Go server running on http://localhost:8080 ?";
        } else if (error.response?.data?.error) {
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

  useEffect(() => {
    fetchLinks();
  }, []);

  const refresh = async () => {
    setRefreshing(true);
    await fetchLinks();
    setRefreshing(false);
    toast.success("Dashboard refreshed");
  };

  const copyLink = (url: string) => {
    navigator.clipboard.writeText(url);
    toast.success("Link copied!");
  };

  if (isLoading) {
    return (
      <div className="text-center py-20">
        <div className="animate-spin w-8 h-8 border-4 border-button border-t-transparent rounded-full mx-auto mb-4"></div>
        <p className="text-paragraph">Loading your links...</p>
      </div>
    );
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-10">
        <div>
          <h1 className="text-4xl font-bold tracking-tight text-heading">
            Dashboard
          </h1>
          <p className="text-paragraph mt-1">Your shortened links and stats</p>
        </div>

        <button
          onClick={refresh}
          disabled={refreshing}
          className="flex items-center gap-2 px-5 py-3 bg-surface border border-border 
                     hover:border-button rounded-2xl transition-colors disabled:opacity-50"
        >
          <RefreshCw
            className={`w-4 h-4 ${refreshing ? "animate-spin" : ""}`}
          />
          Refresh
        </button>
      </div>

      {links.length === 0 ? (
        <div className="bg-surface border border-border rounded-3xl p-16 text-center">
          <p className="text-paragraph text-lg">
            You haven't shortened any links yet.
          </p>
          <a href="/" className="text-button hover:underline mt-4 inline-block">
            Go shorten your first link →
          </a>
        </div>
      ) : (
        <div className="grid gap-6">
          {links.map((link) => (
            <div
              key={link.short_code}
              className="bg-surface border border-border rounded-3xl p-8 hover:border-button/50 transition-colors"
            >
              <div className="flex flex-col md:flex-row md:items-center gap-6">
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-3 mb-3">
                    <code className="font-mono text-xl text-heading break-all">
                      {link.short_url}
                    </code>
                    <button
                      onClick={() => copyLink(link.short_url)}
                      className="p-2 hover:bg-border rounded-xl transition-colors"
                    >
                      <Copy className="w-4 h-4 text-button" />
                    </button>
                  </div>

                  <p className="text-paragraph text-sm break-all line-clamp-2">
                    {link.original_url}
                  </p>
                </div>

                <div className="flex flex-col md:flex-row gap-6 md:gap-10 text-sm">
                  <div>
                    <p className="text-paragraph">Clicks</p>
                    <p className="text-3xl font-semibold text-heading">
                      {link.click_count}
                    </p>
                  </div>

                  {link.last_visited && (
                    <div>
                      <p className="text-paragraph">Last visited</p>
                      <p className="text-heading">
                        {new Date(link.last_visited).toLocaleDateString()}
                      </p>
                    </div>
                  )}

                  {link.expires_at && (
                    <div>
                      <p className="text-paragraph">Expires</p>
                      <p className="text-heading">
                        {new Date(link.expires_at).toLocaleDateString()}
                      </p>
                    </div>
                  )}
                </div>
              </div>

              <a
                href={link.short_url}
                target="_blank"
                rel="noopener noreferrer"
                className="mt-6 inline-flex items-center gap-2 text-button hover:underline text-sm"
              >
                Visit link <ExternalLink className="w-4 h-4" />
              </a>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
