import axios from "axios";
import type { ShortenResponse } from "./types";

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || "http://localhost:8080",
  timeout: 10000,
  headers: {
    "Content-Type": "application/json",
  },
});

// Request interceptor
api.interceptors.request.use((config) => {
  console.log(`🚀 ${config.method?.toUpperCase()} ${config.url}`);
  return config;
});

// Response interceptor
api.interceptors.response.use(
  (response) => response,
  (error) => {
    console.error("❌ API Error:", error.response?.data || error.message);
    return Promise.reject(error);
  },
);

export const shortenUrl = (url: string) =>
  api.post<ShortenResponse>("/api/shorten", { url });

export const getStats = (code: string) => api.get(`/api/stats/${code}`);

export default api;
