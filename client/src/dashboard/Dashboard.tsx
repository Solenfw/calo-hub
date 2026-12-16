"use client";

import {
  BookOpen,
  RefreshCw,
  CheckSquare,
  ArrowRight,
  Rocket,
  Layers,
} from 'lucide-react';
import { motion } from 'motion/react';
import Link from 'next/link';
import { displayNameOf } from '@/auth/authHandlers';
import { useCurrentUser } from '@/auth/CurrentUser';

export function Dashboard() {
  const user = useCurrentUser();

  return (
    <div className="max-w-6xl mx-auto">
      {/* Welcome Hero Section */}
      <section className="mb-12">
        <motion.div 
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5 }}
          className="max-w-4xl"
        >
          <h1 className="text-5xl font-extrabold text-on-surface tracking-tight mb-4 leading-tight">
            Welcome back{user ? <>, <span className="text-primary">{displayNameOf(user)}</span></> : null}.
          </h1>
          <p className="text-on-surface-variant text-lg max-w-2xl leading-relaxed">
            Access your medical production suite. Efficiently manage catalogs, convert medical documentation, and streamline your clinical workflow with precision tools.
          </p>
        </motion.div>
      </section>

      {/* Bento Tool Grid */}
      <section className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-12">
        {/* Online Catalog Card */}
        <motion.div 
          whileHover={{ scale: 1.01 }}
          className="group lg:col-span-2 bg-surface-container-lowest p-8 rounded-xl ambient-shadow flex flex-col justify-between hover:bg-surface-container-low transition-all duration-300 overflow-hidden relative"
        >
          <div className="relative z-10">
            <div className="w-12 h-12 rounded-lg bg-primary-container text-primary flex items-center justify-center mb-6">
              <BookOpen className="w-6 h-6" />
            </div>
            <h2 className="text-2xl font-bold text-on-surface mb-2">Online Catalog</h2>
            <p className="text-on-surface-variant max-w-md">Browse and manage our extensive database of medical supplies and production components with real-time inventory tracking.</p>
          </div>
          <div className="mt-8 flex items-center gap-2 text-primary font-semibold text-sm group-hover:gap-4 transition-all">
            <Link href="/catalog">Open Catalog</Link>
            <ArrowRight className="w-4 h-4" />
          </div>
          <div className="absolute right-[-10%] bottom-[-10%] opacity-5 group-hover:opacity-10 transition-opacity">
            <BookOpen className="w-48 h-48" />
          </div>
        </motion.div>

        {/* Quick Convert Card */}
        <motion.div 
          whileHover={{ scale: 1.01 }}
          className="group bg-surface-container-lowest p-8 rounded-xl ambient-shadow flex flex-col justify-between hover:bg-surface-container-low transition-all duration-300"
        >
          <div>
            <div className="w-12 h-12 rounded-lg bg-tertiary-container text-tertiary flex items-center justify-center mb-6">
              <RefreshCw className="w-6 h-6" />
            </div>
            <h2 className="text-2xl font-bold text-on-surface mb-2">Quick Convert</h2>
            <p className="text-on-surface-variant">Rapidly transform medical units and technical specifications between international standards.</p>
          </div>
          <div className="mt-8 flex items-center gap-2 text-primary font-semibold text-sm group-hover:gap-4 transition-all">
            <Link href="/convert">Start Converting</Link>
            <ArrowRight className="w-4 h-4" />
          </div>
        </motion.div>

        {/* Report Card */}
        <motion.div
          whileHover={{ scale: 1.01 }}
            className="group md:col-span-2 lg:col-span-2 bg-primary text-on-primary p-8 rounded-xl shadow-[0_12px_40px_rgba(0,93,182,0.15)] flex items-center justify-between hover:bg-primary-dim transition-all duration-300 relative overflow-hidden"
        >
          <div className="max-w-md relative z-10">
            <div className="w-12 h-12 rounded-lg bg-white/20 flex items-center justify-center mb-6">
              <CheckSquare className="w-6 h-6" />
            </div>
            <h2 className="text-3xl font-bold mb-3">Report Studio</h2>
            <p className="text-white/80 text-lg leading-relaxed">Manage Martin reports, edit instrument lists, and export final PDF packs for your clinical documentation workflow.</p>
            <div className="mt-8 inline-flex items-center gap-4 bg-white text-primary px-6 py-3 rounded-lg font-bold text-sm hover:-translate-y-0.5 transition-transform">
              <Link href="/report">Open Report Studio</Link>
              <Rocket className="w-4 h-4" />
            </div>
          </div>
          <div className="hidden lg:block w-1/3 h-full relative">
            <div className="absolute inset-0 flex items-center justify-center">
              <div className="w-48 h-48 bg-white/10 rounded-full blur-3xl animate-pulse"></div>
            </div>
            <img 
              src="https://picsum.photos/seed/medical-lab/400/400" 
              alt="Medical Technology" 
              className="rounded-xl object-cover h-full w-full opacity-90"
              referrerPolicy="no-referrer"
            />
          </div>
        </motion.div>

        {/* Product Categories Card */}
        <motion.div
          whileHover={{ scale: 1.01 }}
          className="group md:col-span-2 lg:col-span-1 bg-surface-container-lowest p-8 rounded-xl ambient-shadow flex flex-col justify-between hover:bg-surface-container-low transition-all duration-300 relative overflow-hidden"
        >
          <div className="relative z-10">
            <div className="w-12 h-12 rounded-lg bg-secondary-container text-secondary flex items-center justify-center mb-6">
              <Layers className="w-6 h-6" />
            </div>
            <h2 className="text-2xl font-bold text-on-surface mb-2">Product Categories</h2>
            <p className="text-on-surface-variant">Browse KLS Martin instrument sets by category, preview their contents, and download them as PDF or Excel.</p>
          </div>
          <div className="mt-8 flex items-center gap-2 text-primary font-semibold text-sm group-hover:gap-4 transition-all">
            <Link href="/categories">Browse Sets</Link>
            <ArrowRight className="w-4 h-4" />
          </div>
          <div className="absolute right-[-10%] bottom-[-10%] opacity-5 group-hover:opacity-10 transition-opacity">
            <Layers className="w-40 h-40" />
          </div>
        </motion.div>
      </section>
    </div>
  );
}
