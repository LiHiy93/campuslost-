const BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

function getAuthHeaders(): HeadersInit {
  // В dev-режиме используем X-Debug-Telegram-Id
  // В production Mini App передаёт window.Telegram.WebApp.initData
  const debugId = import.meta.env.VITE_DEBUG_TELEGRAM_ID;
  if (debugId) {
    return { 'X-Debug-Telegram-Id': debugId };
  }

  const tg = (window as any).Telegram?.WebApp;
  if (tg?.initData) {
    return { 'X-Telegram-Init-Data': tg.initData };
  }

  return {};
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...getAuthHeaders(),
      ...options.headers,
    },
  });

  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `HTTP ${res.status}`);
  }

  return res.json();
}

export const api = {
  getMe: () => request<User>('/api/me'),

  getItems: (limit = 20, offset = 0) =>
    request<Item[]>(`/api/items?limit=${limit}&offset=${offset}`),

  getItem: (id: string) => request<Item>(`/api/items/${id}`),

  createItem: (data: CreateItemInput) =>
    request<Item>('/api/items', { method: 'POST', body: JSON.stringify(data) }),

  getMyItems: () => request<Item[]>('/api/my/items'),

  updateItemStatus: (id: string, status: string) =>
    request(`/api/items/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status }) }),

  getMyMatches: () => request<Match[]>('/api/my/matches'),

  getMatch: (id: string) => request<Match>(`/api/matches/${id}`),

  createClaim: (matchId: string, message: string) =>
    request<Claim>(`/api/matches/${matchId}/claim`, {
      method: 'POST',
      body: JSON.stringify({ message }),
    }),

  getMyClaims: () => request<Claim[]>('/api/my/claims'),
};

export interface User {
  id: string;
  telegram_id: number;
  username: string;
  first_name: string;
  last_name: string;
  created_at: string;
}

export interface Item {
  id: string;
  user_id: string;
  type: 'lost' | 'found';
  category: string;
  title: string;
  description: string;
  location: string;
  event_time: string;
  status: 'active' | 'claimed' | 'returned' | 'expired';
  photo_file_id?: string;
  created_at: string;
  updated_at: string;
}

export interface Match {
  id: string;
  lost_item_id: string;
  found_item_id: string;
  score: number;
  status: 'pending' | 'accepted' | 'rejected' | 'expired';
  created_at: string;
}

export interface Claim {
  id: string;
  match_id: string;
  claimant_id: string;
  message: string;
  status: 'pending' | 'approved' | 'rejected';
  created_at: string;
}

export interface CreateItemInput {
  type: 'lost' | 'found';
  category: string;
  title: string;
  description: string;
  location: string;
  event_time: string;
  photo_file_id?: string;
}
