import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { api } from '../api/client';

export default function ClaimForm() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [message, setMessage] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!id) return;
    setLoading(true);
    setError('');
    try {
      await api.createClaim(id, message);
      alert('Заявка отправлена! Владелец получит уведомление.');
      navigate('/my-matches');
    } catch (err: any) {
      setError(err.message || 'Ошибка при отправке');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="page">
      <button className="back-btn" onClick={() => navigate(-1)}>← Назад</button>
      <h1 className="page-title">Это моя вещь!</h1>
      <p className="hint-text">Напишите сообщение владельцу объявления. Опишите вещь так, чтобы её можно было идентифицировать.</p>

      <form onSubmit={handleSubmit} className="form">
        <div className="form-group">
          <label>Сообщение *</label>
          <textarea
            placeholder="Например: Мои наушники белые, в чехле написано моё имя..."
            value={message}
            onChange={e => setMessage(e.target.value)}
            required
            rows={4}
          />
        </div>

        {error && <p className="error">{error}</p>}

        <button type="submit" className="btn btn-primary" disabled={loading}>
          {loading ? 'Отправка...' : 'Отправить заявку'}
        </button>
      </form>
    </div>
  );
}
