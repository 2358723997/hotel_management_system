import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { Header } from './components/layout/Header';
import { Sidebar } from './components/layout/Sidebar';
import { PropertyList } from './pages/PropertyList';
import RoomTypeList from './pages/RoomTypeList';
import RoomList from './pages/RoomList';
import './index.css';

function App() {
  return (
    <Router>
      <div className="min-h-screen bg-background">
        <Header />
        <div className="flex">
          <Sidebar />
          <main className="flex-1 p-6">
            <Routes>
              <Route path="/" element={<PropertyList />} />
              <Route path="/properties" element={<PropertyList />} />
              <Route path="/room-types" element={<RoomTypeList />} />
              <Route path="/rooms" element={<RoomList />} />
            </Routes>
          </main>
        </div>
      </div>
    </Router>
  );
}

export default App;