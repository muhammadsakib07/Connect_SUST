import { useEffect, useState } from "react";
import "./index.css";
import Feed from "./components/Feed";
import CreatePost from "./components/CreatePost";
import Auth from "./components/Auth";
import { api, authStorage } from "./lib/api";
import Profile from "./components/Profile";
import Notifications from "./components/Notifications";



const navigation = [
  { label: "Home", icon: "⌂", categoryId: "" },
  { label: "Lost & Found", icon: "⌕", categoryId: "2" },
  { label: "Marketplace", icon: "▣", categoryId: "3" },
  { label: "To-Let", icon: "⌂", categoryId: "4" },
  { label: "Give Away", icon: "♡", categoryId: "5" },
  { label: "Services", icon: "⚙", categoryId: "6" },
  { label: "Notifications", icon: "♧", categoryId: "notifications" },
];


function App() {
  const [activePage, setActivePage] = useState("Home");
  const [showCreatePost, setShowCreatePost] = useState(false);
  const [feedRefresh, setFeedRefresh] = useState(0);
  const [showAuth, setShowAuth] = useState(false);
  const [currentUser, setCurrentUser] = useState(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState("");
  const [suggestions, setSuggestions] = useState([]);
  const [showSuggestions, setShowSuggestions] = useState(false);
  const [showProfile, setShowProfile] = useState(false);
  const [showNotifications, setShowNotifications] = useState(false);
  useEffect(() => {
    if (!authStorage.getToken()) return;

    api.getMyProfile()
      .then(setCurrentUser)
      .catch(() => {
        authStorage.removeToken();
        setCurrentUser(null);
      });
  }, []);

  useEffect(() => {
    const query = searchQuery.trim();

    if (query.length < 2) {
      setSuggestions([]);
      return;
    }

    const timer = setTimeout(async () => {
      try {
        const data = await api.searchPosts(query, 5, 0);
        setSuggestions(data.posts || []);
      } catch (error) {
        console.error("Search suggestions failed:", error);
        setSuggestions([]);
      }
    }, 300);

    return () => clearTimeout(timer);
  }, [searchQuery]);
  return (
    <div
      className="app"
      onClick={() => setShowSuggestions(false)}
    >
      {/* Top navigation */}
      <header className="topbar">
        <div className="brand">
          <div className="brand-icon">C</div>
          <span>Connect<span className="brand-highlight">SUST</span></span>
        </div>


        <div className="search-box">
          <span>⌕</span>

          <input
            type="text"
            placeholder="Search posts..."
            value={searchQuery}
            onFocus={() => setShowSuggestions(true)}
            onChange={(e) => {
              setSearchQuery(e.target.value);
              setSelectedCategory("");
              setActivePage("Search");
              setShowSuggestions(true);
            }}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                setShowSuggestions(false);
              }

              if (e.key === "Escape") {
                setShowSuggestions(false);
              }
            }}
          />

          {searchQuery && (
            <button
              type="button"
              onClick={() => {
                setSearchQuery("");
                setSuggestions([]);
                setShowSuggestions(false);
                setActivePage("Home");
              }}
            >
              ×
            </button>
          )}

          {showSuggestions && searchQuery.trim().length >= 2 && (
            <div className="search-suggestions">
              {suggestions.length > 0 ? (
                suggestions.map((post) => (
                  <button
                    type="button"
                    key={post.id}
                    className="search-suggestion"
                    onClick={() => {
                      setSearchQuery(post.title);
                      setSelectedCategory("");
                      setActivePage("Search");
                      setShowSuggestions(false);
                    }}
                  >
                    <strong>{post.title}</strong>
                    <small>
                      {post.category_name || "General"} ·{" "}
                      {(post.content || "").slice(0, 65)}
                    </small>
                  </button>
                ))
              ) : (
                <p className="suggestion-empty">No matching posts found.</p>
              )}
            </div>
          )}
        </div>


            <div className="top-actions">
        {currentUser && <Notifications />}
            {currentUser ? (
      <button
        className="profile-button"
        title="My Profile"
        onClick={() => setShowProfile(true)}
      >
        {(currentUser.full_name || "S").charAt(0).toUpperCase()}
      </button>
    ) : (
      <button
        className="login-button"
        onClick={() => setShowAuth(true)}
      >
        Log In
      </button>
    )}
        </div>
      </header>

      {/* Main page */}
      <div className="page-layout">
        {/* Left sidebar */}
        <aside className="sidebar">
          <p className="sidebar-heading">MENU</p>

          <nav>
            {navigation.map((item) => (
              <button
                key={item.label}
                className={`nav-item ${activePage === item.label ? "active" : ""
                  }`}
            onClick={() => {
              setActivePage(item.label);
              setShowNotifications(item.label === "Notifications");
              setShowProfile(false);
              setSelectedCategory(
                item.label === "Notifications" ? "" : item.categoryId
              );
              setSearchQuery("");
            }}
              >
                <span className="nav-icon">{item.icon}</span>
                {item.label}
              </button>
            ))}
          </nav>

          <div className="sidebar-divider" />

          <p className="sidebar-heading">COMMUNITY</p>
          <div className="community-card">
            <div className="community-logo">SUST</div>
            <div>
              <strong>Shahjalal University</strong>
              <small>of Science & Technology</small>
            </div>
          </div>

          <div className="sidebar-footer">
            ConnectSUST © 2026
            <p>Built for the SUST community.</p>
          </div>
        </aside>

        {/* Center content */}
        <main className="main-content">
          <div className="page-heading">
            <div>
              <p className="eyebrow">CONNECT WITH YOUR COMMUNITY</p>
              <h1>{activePage}</h1>
              <p className="page-description">
                Discover what's happening in the SUST community.
              </p>
            </div>

            <button
              className="create-button"
              onClick={() => {
                if (currentUser) {
                  setShowCreatePost(true);
                } else {
                  setShowAuth(true);
                }
              }}
            >
              <span>＋</span> Create Post
            </button>
          </div>

          <section className="welcome-card">
            <div className="welcome-content">
              <span className="welcome-tag">WELCOME TO CONNECTSUST</span>
              <h2>Your campus.<br />Your community.</h2>
              <p>
                Discover opportunities, share updates, find what you need,
                and connect with fellow SUST students.
              </p>
              <button
                className="welcome-button"
                onClick={() => setActivePage("Home")}
              >
                Explore community →
              </button>
            </div>
            <div className="welcome-decoration">SUST</div>
          </section>

          <div className="section-heading">
            <div>
              <h2>Community Feed</h2>
              <p>Latest updates from your campus</p>
            </div>
          </div>

                        {showProfile && currentUser ? (
            <Profile
              onLogout={() => {
                api.logout();
                setCurrentUser(null);
                setShowProfile(false);
              }}
            />
          ) : (
            <Feed
              currentUser={currentUser}
              onLoginRequired={() => setShowAuth(true)}
              searchQuery={searchQuery}
              selectedCategory={selectedCategory}
              refreshKey={feedRefresh}
            />
          )}
        </main>

        {/* Right sidebar */}
        <aside className="right-sidebar">
          <section className="info-card">
            <h3>About ConnectSUST</h3>
            <p>
              A community platform designed to help SUST students
              share, discover, and help each other.
            </p>
            <div className="info-divider" />
            <div className="info-stat">
              <span>University</span>
              <strong>SUST, Sylhet</strong>
            </div>
            <div className="info-stat">
              <span>Platform</span>
              <strong>Student Community</strong>
            </div>
          </section>

          <section className="quick-links">
            <h3>Explore ConnectSUST</h3>
            {["Lost & Found", "Marketplace", "To-Let", "Give Away", "Services"].map(
              (item) => (
                <button key={item} onClick={() => {
                  const selected = navigation.find(
                    (nav) => nav.label === item
                  );

                  if (selected) {
                    setActivePage(selected.label);
                    setSelectedCategory(selected.categoryId);
                    setSearchQuery("");
                  }
                }}>
                  <span>{item}</span>
                  <span>→</span>
                </button>
              )
            )}
          </section>

          <p className="right-footer">
            Made for students, by students.
          </p>
        </aside>
      </div>
      {showCreatePost && (
        <CreatePost
          onClose={() => setShowCreatePost(false)}
          onCreated={() => setFeedRefresh((value) => value + 1)}
        />
      )}
      {showAuth && (
        <Auth
          onClose={() => setShowAuth(false)}
          onLogin={(profile) => setCurrentUser(profile)}
        />
      )}
    </div>
  );
}

export default App;