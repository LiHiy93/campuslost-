import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import type { Match } from '../api/client';

export default function MyMatches() {
  const navigate = useNavigate();
  const [matches, setMatches] = useState<Match[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.getMyMatches().then(setMatches).finally(() => setLoading(false));
  }, []);

  return (
    <div className="page">
      <button className="back-btn" onClick={() => navigate(-1)}>← Назад</button>
      <h1 className="page-title">Совпадения</h1>
      <p className="hint-text">Система нашла возможные совпадения для ваших объявлений</p>

      {loading && <p className="hint">Загрузка...</p>}

      <div className="items-list">
        {matches.map(match => (
          <MatchCard key={match.id} match={match} onClaim={() => navigate(`/matches/${match.id}/claim`)} />
        ))}
        {!loading && matches.length === 0 && (
          <p className="hint">Совпадений пока нет. Система автоматически уведомит вас, когда найдёт похожие объявления.</p>
        )}
      </div>
    </div>
  );
}

function MatchCard({ match, onClaim }: { match: Match; onClaim: () => void }) {
  return (
    <div className="match-card">
      <div className="match-card__score">
        <span className="score-value">{match.score}%</span>
        <span className="score-label">совпадение</span>
      </div>
      <div className="match-card__info">
        <div className="match-card__ids">
          <span>🔴 Потеряно: {match.lost_item_id.slice(0, 8)}...</span>
          <span>🟢 Найдено: {match.found_item_id.slice(0, 8)}...</span>
        </div>
        <div className="match-card__date">{new Date(match.created_at).toLocaleDateString('ru-RU')}</div>
        <span className={`status status--${match.status}`}>{match.status}</span>
      </div>
      {match.status === 'pending' && (
        <button className="btn btn-primary btn-sm" onClick={onClaim}>
          Это моя вещь!
        </button>
      )}
    </div>
  );
}
