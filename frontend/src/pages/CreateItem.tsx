import { useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { api } from '../api/client';
import type { CreateItemInput } from '../api/client';

const CATEGORIES = ['electronics', 'documents', 'clothes', 'keys', 'bags', 'other'];
const CATEGORY_LABELS: Record<string, string> = {
  electronics: 'Электроника',
  documents: 'Документы',
  clothes: 'Одежда',
  keys: 'Ключи',
  bags: 'Сумки / рюкзаки',
  other: 'Другое',
};

export default function CreateItem() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const defaultType = (params.get('type') as 'lost' | 'found') || 'lost';

  const [form, setForm] = useState<CreateItemInput>({
    type: defaultType,
    category: '',
    title: '',
    description: '',
    location: '',
    event_time: new Date().toISOString().slice(0, 16),
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  function set(field: keyof CreateItemInput, value: string) {
    setForm(prev => ({ ...prev, [field]: value }));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const payload: CreateItemInput = {
        ...form,
        event_time: new Date(form.event_time).toISOString(),
      };
      await api.createItem(payload);
      navigate('/my-items');
    } catch (err: any) {
      setError(err.message || 'Ошибка при создании');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="page">
      <button className="back-btn" onClick={() => navigate(-1)}>← Назад</button>
      <h1 className="page-title">
        {form.type === 'lost' ? '😔 Я потерял' : '🎉 Я нашёл'}
      </h1>

      <form onSubmit={handleSubmit} className="form">
        <div className="form-group">
          <label>Тип объявления</label>
          <div className="toggle-group">
            <button type="button" className={`toggle-btn ${form.type === 'lost' ? 'active' : ''}`} onClick={() => set('type', 'lost')}>Потерял</button>
            <button type="button" className={`toggle-btn ${form.type === 'found' ? 'active' : ''}`} onClick={() => set('type', 'found')}>Нашёл</button>
          </div>
        </div>

        <div className="form-group">
          <label>Категория *</label>
          <select value={form.category} onChange={e => set('category', e.target.value)} required>
            <option value="">Выберите категорию</option>
            {CATEGORIES.map(c => <option key={c} value={c}>{CATEGORY_LABELS[c]}</option>)}
          </select>
        </div>

        <div className="form-group">
          <label>Название *</label>
          <input
            type="text"
            placeholder="Например: Белые наушники AirPods"
            value={form.title}
            onChange={e => set('title', e.target.value)}
            required
            maxLength={255}
          />
        </div>

        <div className="form-group">
          <label>Описание *</label>
          <textarea
            placeholder="Опишите вещь подробнее: цвет, особые приметы..."
            value={form.description}
            onChange={e => set('description', e.target.value)}
            required
            rows={3}
          />
        </div>

        <div className="form-group">
          <label>Место *</label>
          <input
            type="text"
            placeholder="Например: Корпус Б, 3 этаж"
            value={form.location}
            onChange={e => set('location', e.target.value)}
            required
          />
        </div>

        <div className="form-group">
          <label>Дата и время *</label>
          <input
            type="datetime-local"
            value={form.event_time}
            onChange={e => set('event_time', e.target.value)}
            required
          />
        </div>

        {error && <p className="error">{error}</p>}

        <button type="submit" className="btn btn-primary" disabled={loading}>
          {loading ? 'Публикация...' : 'Опубликовать'}
        </button>
      </form>
    </div>
  );
}
