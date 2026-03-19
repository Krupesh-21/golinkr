import { Outlet } from "react-router-dom";
import Header from "./header";
import { Toaster } from "react-hot-toast";

export default function Layout() {
  return (
    <div className="min-h-screen bg-background">
      <Header />
      <main className="max-w-6xl mx-auto px-6 py-10">
        <Outlet />
      </main>
      <Toaster />
    </div>
  );
}
