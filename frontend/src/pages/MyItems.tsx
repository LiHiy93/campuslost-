import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import type { Item } from '../api/client';

export default function MyItems() {
  const navigate = useNavigate();
  const [items, setItems] = useState<Item[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.getMyItems().then(setItems).finally(() => setLoading(false));
  }, []);

  async function closeItem(id: string) {
    if (!confirm('Закрыть объявление как возвращённое?')) return;
    await api.updateItemStatus(id, 'returned');
    setItems(prev => prev.map(i => i.id === id ? { ...i, status: 'returned' } : i));
  }

  return (
    <div className="page">
      <button className="back-btn" onClick={() => navigate(-1)}>← Назад</button>
      <h1 className="page-title">Мои объявления</h1>

      {loading && <p className="hint">Загрузка...</p>}

      <div className="items-list">
        {items.map(item => (
          <div key={item.id} className={`item-card item-card--${item.type}`}>
            <div className="item-card__header">
              <div className="item-card__badge">{item.type === 'lost' ? 'Потеряно' : 'Найдено'}</div>
              <span className={`status status--${item.status}`}>{item.status}</span>
            </div>
            <div className="item-card__title" onClick={() => navigate(`/items/${item.id}`)}>
              {item.title}
            </div>
            <div className="item-card__meta">
              <span>📍 {item.location}</span>
              <span>{new Date(item.event_time).toLocaleDateString('ru-RU')}</span>
            </div>
            {item.status === 'active' && (
              <button className="btn btn-secondary btn-sm" onClick={() => closeItem(item.id)}>
                Закрыть
              </button>
            )}
          </div>
        ))}
        {!loading && items.length === 0 && (
          <p className="hint">У вас нет объявлений. <span className="link" onClick={() => navigate('/')}>Создать?</span></p>
        )}
      </div>
    </div>
  );
}
