import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import type { Item } from '../api/client';

export default function Home() {
  const navigate = useNavigate();
  const [items, setItems] = useState<Item[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    api.getItems().then(setItems).catch(() => setError('Не удалось загрузить объявления')).finally(() => setLoading(false));
  }, []);

  return (
    <div className="page">
      <h1 className="page-title">CampusLost</h1>

      <div className="action-buttons">
        <button className="btn btn-lost" onClick={() => navigate('/create?type=lost')}>
          😔 Я потерял
        </button>
        <button className="btn btn-found" onClick={() => navigate('/create?type=found')}>
          🎉 Я нашёл
        </button>
      </div>

      <div className="section">
        <div className="section-header">
          <h2>Последние объявления</h2>
          <button className="link-btn" onClick={() => navigate('/my-items')}>Мои →</button>
        </div>

        {loading && <p className="hint">Загрузка...</p>}
        {error && <p className="error">{error}</p>}

        <div className="items-list">
          {items.map(item => (
            <ItemCard key={item.id} item={item} onClick={() => navigate(`/items/${item.id}`)} />
          ))}
          {!loading && items.length === 0 && (
            <p className="hint">Объявлений пока нет. Будьте первым!</p>
          )}
        </div>
      </div>
    </div>
  );
}

function ItemCard({ item, onClick }: { item: Item; onClick: () => void }) {
  return (
    <div className={`item-card item-card--${item.type}`} onClick={onClick}>
      <div className="item-card__badge">{item.type === 'lost' ? 'Потеряно' : 'Найдено'}</div>
      <div className="item-card__title">{item.title}</div>
      <div className="item-card__meta">
        <span>{item.category}</span>
        <span>📍 {item.location}</span>
      </div>
    </div>
  );
}
