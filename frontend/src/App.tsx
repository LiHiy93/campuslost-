import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import Home from './pages/Home';
import CreateItem from './pages/CreateItem';
import ItemDetails from './pages/ItemDetails';
import MyItems from './pages/MyItems';
import MyMatches from './pages/MyMatches';
import ClaimForm from './pages/ClaimForm';
import './index.css';

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/create" element={<CreateItem />} />
        <Route path="/items/:id" element={<ItemDetails />} />
        <Route path="/my-items" element={<MyItems />} />
        <Route path="/my-matches" element={<MyMatches />} />
        <Route path="/matches/:id/claim" element={<ClaimForm />} />
        <Route path="*" element={<Navigate to="/" />} />
      </Routes>
    </BrowserRouter>
  );
}
