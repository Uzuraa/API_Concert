import { useEffect, useState } from "react";
import { api } from "./api";

const emptyArtist = { name: "", genre: "" };
const emptyVenue = { city: "", country: "" };
const emptyConcert = { date: "", artist_id: "", venue_id: "" };

export default function App() {
  const [artists, setArtists] = useState([]);
  const [venues, setVenues] = useState([]);
  const [concerts, setConcerts] = useState([]);
  const [error, setError] = useState("");

  const [artistForm, setArtistForm] = useState(emptyArtist);
  const [venueForm, setVenueForm] = useState(emptyVenue);
  const [concertForm, setConcertForm] = useState(emptyConcert);

  async function loadAll() {
    try {
      const [a, v, c] = await Promise.all([
        api.getAll("artists"),
        api.getAll("venues"),
        api.getAll("concerts"),
      ]);
      setArtists(a);
      setVenues(v);
      setConcerts(c);
      setError("");
    } catch (e) {
      setError(e.message);
    }
  }

  useEffect(() => {
    loadAll();
  }, []);

  // Ajoute (pas d'id) ou modifie (id présent) selon le formulaire
  async function save(e, resource, form, reset, empty) {
    e.preventDefault();
    try {
      if (form.id) {
        await api.update(resource, form.id, form);
      } else {
        await api.create(resource, form);
      }
      reset(empty);
      await loadAll();
    } catch (err) {
      setError(err.message);
    }
  }

  async function remove(resource, id) {
    try {
      await api.remove(resource, id);
      await loadAll();
    } catch (err) {
      setError(err.message);
    }
  }

  // Supprime un artiste ET ses concerts (sinon concerts orphelins)
  async function deleteArtist(id) {
    if (!confirm("Supprimer cet artiste et ses concerts ?")) return;
    try {
      for (const c of concerts.filter((c) => c.artist_id === id)) {
        await api.remove("concerts", c.id);
      }
      await api.remove("artists", id);
      await loadAll();
    } catch (err) {
      setError(err.message);
    }
  }

  // Idem pour un lieu
  async function deleteVenue(id) {
    if (!confirm("Supprimer ce lieu et ses concerts ?")) return;
    try {
      for (const c of concerts.filter((c) => c.venue_id === id)) {
        await api.remove("concerts", c.id);
      }
      await api.remove("venues", id);
      await loadAll();
    } catch (err) {
      setError(err.message);
    }
  }

  const artistName = (id) => artists.find((a) => a.id === id)?.name ?? "?";
  const venueName = (id) => {
    const v = venues.find((v) => v.id === id);
    return v ? `${v.city} (${v.country})` : "?";
  };

  return (
    <div style={{ maxWidth: 700, margin: "2rem auto", fontFamily: "sans-serif" }}>
      <h1>🎤 Concerts</h1>
      {error && <p style={{ color: "red" }}>{error}</p>}

      {/* ---------- ARTISTES ---------- */}
      <h2>Artistes</h2>
      <ul>
        {artists.map((a) => (
          <li key={a.id}>
            {a.name} : {a.genre}{" "}
            <button onClick={() => setArtistForm(a)}>Modifier</button>{" "}
            <button onClick={() => deleteArtist(a.id)}>Supprimer</button>
          </li>
        ))}
      </ul>
      <form
        onSubmit={(e) =>
          save(e, "artists", artistForm, setArtistForm, emptyArtist)
        }
      >
        <input
          placeholder="Nom"
          value={artistForm.name}
          onChange={(e) => setArtistForm({ ...artistForm, name: e.target.value })}
          required
        />
        <input
          placeholder="Genre"
          value={artistForm.genre}
          onChange={(e) => setArtistForm({ ...artistForm, genre: e.target.value })}
          required
        />
        <button type="submit">{artistForm.id ? "Enregistrer" : "Ajouter"}</button>
        {artistForm.id && (
          <button type="button" onClick={() => setArtistForm(emptyArtist)}>
            Annuler
          </button>
        )}
      </form>

      {/* ---------- LIEUX ---------- */}
      <h2>Lieux</h2>
      <ul>
        {venues.map((v) => (
          <li key={v.id}>
            {v.city} ({v.country}){" "}
            <button onClick={() => setVenueForm(v)}>Modifier</button>{" "}
            <button onClick={() => deleteVenue(v.id)}>Supprimer</button>
          </li>
        ))}
      </ul>
      <form
        onSubmit={(e) => save(e, "venues", venueForm, setVenueForm, emptyVenue)}
      >
        <input
          placeholder="Ville"
          value={venueForm.city}
          onChange={(e) => setVenueForm({ ...venueForm, city: e.target.value })}
          required
        />
        <input
          placeholder="Pays"
          value={venueForm.country}
          onChange={(e) => setVenueForm({ ...venueForm, country: e.target.value })}
          required
        />
        <button type="submit">{venueForm.id ? "Enregistrer" : "Ajouter"}</button>
        {venueForm.id && (
          <button type="button" onClick={() => setVenueForm(emptyVenue)}>
            Annuler
          </button>
        )}
      </form>

      {/* ---------- CONCERTS ---------- */}
      <h2>Concerts</h2>
      <ul>
        {concerts.map((c) => (
          <li key={c.id}>
            {c.date} : {artistName(c.artist_id)} à {venueName(c.venue_id)}{" "}
            <button onClick={() => setConcertForm(c)}>Modifier</button>{" "}
            <button onClick={() => remove("concerts", c.id)}>Supprimer</button>
          </li>
        ))}
      </ul>
      <form
        onSubmit={(e) =>
          save(
            e,
            "concerts",
            {
              ...concertForm,
              artist_id: Number(concertForm.artist_id),
              venue_id: Number(concertForm.venue_id),
            },
            setConcertForm,
            emptyConcert
          )
        }
      >
        <input
          placeholder="Date (JJ-MM-AAAA)"
          value={concertForm.date}
          onChange={(e) => setConcertForm({ ...concertForm, date: e.target.value })}
          required
        />
        <select
          value={concertForm.artist_id}
          onChange={(e) =>
            setConcertForm({ ...concertForm, artist_id: e.target.value })
          }
          required
        >
          <option value="">-- Artiste --</option>
          {artists.map((a) => (
            <option key={a.id} value={a.id}>
              {a.name}
            </option>
          ))}
        </select>
        <select
          value={concertForm.venue_id}
          onChange={(e) =>
            setConcertForm({ ...concertForm, venue_id: e.target.value })
          }
          required
        >
          <option value="">-- Lieu --</option>
          {venues.map((v) => (
            <option key={v.id} value={v.id}>
              {v.city} ({v.country})
            </option>
          ))}
        </select>
        <button type="submit">{concertForm.id ? "Enregistrer" : "Ajouter"}</button>
        {concertForm.id && (
          <button type="button" onClick={() => setConcertForm(emptyConcert)}>
            Annuler
          </button>
        )}
      </form>
    </div>
  );
}