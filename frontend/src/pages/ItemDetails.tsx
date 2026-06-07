import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { api } from '../api/client';
import type { Item } from '../api/client';

export default function ItemDetails() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [item, setItem] = useState<Item | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    api.getItem(id).then(setItem).catch(() => setError('Объявление не найдено')).finally(() => setLoading(false));
  }, [id]);

  if (loading) return <div className="page"><p className="hint">Загрузка...</p></div>;
  if (error || !item) return <div className="page"><p className="error">{error}</p></div>;

  return (
    <div className="page">
      <button className="back-btn" onClick={() => navigate(-1)}>← Назад</button>

      <div className={`item-detail item-detail--${item.type}`}>
        <div className="item-detail__badge">{item.type === 'lost' ? 'Потеряно' : 'Найдено'}</div>
        <h1 className="item-detail__title">{item.title}</h1>

        <div className="item-detail__row">
          <span className="label">Категория</span>
          <span>{item.category}</span>
        </div>
        <div className="item-detail__row">
          <span className="label">Место</span>
          <span>📍 {item.location}</span>
        </div>
        <div className="item-detail__row">
          <span className="label">Время</span>
          <span>{new Date(item.event_time).toLocaleString('ru-RU')}</span>
        </div>
        <div className="item-detail__description">
          <span className="label">Описание</span>
          <p>{item.description}</p>
        </div>
        <div className="item-detail__row">
          <span className="label">Статус</span>
          <span className={`status status--${item.status}`}>{item.status}</span>
        </div>
      </div>
    </div>
  );
}
