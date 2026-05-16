// Base path - GitHub Pages gibi alt dizinde çalışırken otomatik algıla
const BASE_PATH = (() => {
  const path = window.location.pathname;
  // /kare_ulued_ai/login -> /kare_ulued_ai/
  const segments = path.split('/').filter(Boolean);
  // Eğer bir alt dizindeyse (github pages gibi) ilk segmenti base olarak al
  if (segments.length > 0 && !['login', 'panel', 'ogrenci-kayit-formu', 'koc-on-basvuru', 'kayit'].includes(segments[0])) {
    return '/' + segments[0];
  }
  return '';
})();

const apiUrl = (endpoint) => {
  // endpoint: "api/login" veya "/api/login" formatında olabilir
  const clean = endpoint.startsWith('/') ? endpoint : '/' + endpoint;
  return BASE_PATH + clean;
};

const menuButton = document.querySelector(".menu-button");
const mobileNav = document.querySelector(".mobile-nav");

menuButton?.addEventListener("click", () => {
  const isOpen = mobileNav.classList.toggle("open");
  menuButton.setAttribute("aria-expanded", String(isOpen));
});

mobileNav?.querySelectorAll("a").forEach((link) => {
  link.addEventListener("click", () => {
    mobileNav.classList.remove("open");
    menuButton?.setAttribute("aria-expanded", "false");
  });
});

const roleContent = {
  admin: {
    title: "Admin operasyon merkezi",
    text: "Tum kullanicilar, eslestirmeler, SMS islemleri, gorus notlari, loglar ve sistem istatistikleri tek ekranda yonetilir.",
    list: [
      "Kullanici ekleme ve guncelleme",
      "Ogrenci-koc ve ogrenci-koordinator eslestirme",
      "Gorusme onayi, log takibi ve SMS gonderimi",
    ],
  },
  koc: {
    title: "Koc takip alani",
    text: "Koclar gorusmeleri planlar, ogrenci gelisimini not eder ve geciken gorusmeler icin hatirlatma akisini takip eder.",
    list: [
      "Duzenli gorusme notlari",
      "Ogrenci bazli gelisim gecmisi",
      "Eksik gorusme uyarilari",
    ],
  },
  koordinator: {
    title: "Vakif koordinator gorunumu",
    text: "Koordinatorler kendi ogrencilerini, ogrenci bilgilerini ve rehber goruslerini admin onayi beklemeden gorebilir.",
    list: [
      "Telefon ve dogum tarihi ile benzersiz dogrulama",
      "Kendi ogrenci listesi",
      "Rehber goruslerine hizli erisim",
    ],
  },
  veli: {
    title: "Veli ve ogrenci iletisim ekrani",
    text: "Veli ve ogrenciler onaylanmis rehber notlarini gorur, admin veya koordinatorlere kayit altinda mesaj gonderebilir.",
    list: [
      "Onayli gorus notlari",
      "Kayitli mesajlasma",
      "Seffaf gelisim takibi",
    ],
  },
};

const roleTitle = document.querySelector("#role-title");
const roleText = document.querySelector("#role-text");
const roleList = document.querySelector("#role-list");

document.querySelectorAll(".role-tab").forEach((tab) => {
  tab.addEventListener("click", () => {
    const role = roleContent[tab.dataset.role];
    if (!role || !roleTitle || !roleText || !roleList) return;

    document.querySelectorAll(".role-tab").forEach((item) => item.classList.remove("active"));
    tab.classList.add("active");
    roleTitle.textContent = role.title;
    roleText.textContent = role.text;
    roleList.innerHTML = role.list.map((item) => `<li>${item}</li>`).join("");
  });
});

const observer = new IntersectionObserver(
  (entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting) {
        entry.target.classList.add("in-view");
        observer.unobserve(entry.target);
      }
    });
  },
  { threshold: 0.16 }
);

document.querySelectorAll("[data-animate]").forEach((element) => observer.observe(element));

const serializeForm = (form) => {
  const payload = {};
  const data = new FormData(form);
  for (const [key, value] of data.entries()) {
    if (payload[key]) {
      payload[key] = `${payload[key]}, ${value}`;
    } else {
      payload[key] = value;
    }
  }
  return payload;
};

const setStatus = (form, message, isError = false) => {
  const output = form.querySelector(".form-status");
  if (!output) return;
  output.textContent = message;
  output.classList.toggle("error", isError);
};

document.querySelectorAll("[data-api-form]").forEach((form) => {
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const endpoint = form.dataset.endpoint;
    const success = form.dataset.success;
    const button = form.querySelector("button[type='submit']");
    if (!endpoint) return;

    button?.setAttribute("disabled", "true");
    setStatus(form, "İşleniyor...");

    try {
      const response = await fetch(apiUrl(endpoint), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(serializeForm(form)),
      });
      const result = await response.json();
      if (!response.ok || result.ok === false) {
        throw new Error(result.error || "İşlem tamamlanamadı.");
      }
      setStatus(form, result.message || "İşlem başarıyla tamamlandı.");
      if (success) {
        window.location.href = BASE_PATH + '/' + success;
      } else {
        form.reset();
      }
    } catch (error) {
      setStatus(form, error.message, true);
    } finally {
      button?.removeAttribute("disabled");
    }
  });
});

const fillSelect = (select, items, placeholder) => {
  if (!select) return;
  select.innerHTML = `<option value="">${placeholder}</option>` + items.map((item) => `<option value="${item.id}">${item.name}</option>`).join("");
};

const setupLocations = async () => {
  const citySelects = document.querySelectorAll("[data-city-select]");
  if (!citySelects.length) return;

  try {
    const cities = await fetch(apiUrl("/api/locations/cities")).then((response) => response.json());
    citySelects.forEach((citySelect) => fillSelect(citySelect, cities, "İl seçiniz"));
  } catch {
    citySelects.forEach((citySelect) => {
      citySelect.innerHTML = '<option value="">İller yüklenemedi</option>';
    });
  }

  citySelects.forEach((citySelect) => {
    citySelect.addEventListener("change", async () => {
      const form = citySelect.closest("form");
      const districtSelect = form?.querySelector("[data-district-select]");
      if (!districtSelect) return;
      districtSelect.disabled = true;
      districtSelect.innerHTML = '<option value="">Yükleniyor...</option>';
      if (!citySelect.value) {
        districtSelect.innerHTML = '<option value="">Önce il seçiniz</option>';
        return;
      }
      try {
        const districts = await fetch(apiUrl(`/api/locations/districts?ilId=${encodeURIComponent(citySelect.value)}`)).then((response) => response.json());
        fillSelect(districtSelect, districts, "İlçe seçiniz");
        districtSelect.disabled = false;
      } catch {
        districtSelect.innerHTML = '<option value="">İlçeler yüklenemedi</option>';
      }
    });
  });
};

const formatDate = (value) => {
  try {
    return new Intl.DateTimeFormat("tr-TR", { dateStyle: "short", timeStyle: "short" }).format(new Date(value));
  } catch {
    return "";
  }
};

const applyRoleVisibility = (role) => {
  document.querySelectorAll("[data-roles]").forEach((element) => {
    const allowedRoles = element.dataset.roles.split(",").map((r) => r.trim());
    if (allowedRoles.includes(role)) {
      element.style.display = "";
    } else {
      element.style.display = "none";
    }
  });
};

const roleLabels = {
  admin: "Yönetici",
  koc: "Koç",
  koordinator: "Koordinatör",
  veli: "Veli",
  ogrenci: "Öğrenci",
};

const loadPanel = async () => {
  const metrics = document.querySelector(".panel-metrics");
  if (!metrics) return;

  let response;
  try {
    response = await fetch(apiUrl("/api/dashboard"));
  } catch (err) {
    console.warn("Backend bağlantısı kurulamadı:", err.message);
    return;
  }
  if (response.status === 401) {
    window.location.href = BASE_PATH + "/login";
    return;
  }
  const data = await response.json();
  const role = data.user.role;

  applyRoleVisibility(role);

  document.querySelector("#panel-user").textContent = `${data.user.name} · ${roleLabels[role] || role}`;

  const stats = data.stats || {};
  const metricItems = [];
  if (stats.students !== undefined) metricItems.push(["Öğrenci", stats.students]);
  if (stats.coaches !== undefined) metricItems.push(["Koç", stats.coaches]);
  if (stats.pendingMeetings !== undefined) metricItems.push(["Onay bekleyen", stats.pendingMeetings]);
  if (stats.visibleNotes !== undefined) metricItems.push(["Onaylı hafta", stats.visibleNotes]);
  if (stats.visibleMeetings !== undefined) metricItems.push(["Onaylı görüşme", stats.visibleMeetings]);
  if (data.missingCoaches?.length) metricItems.push(["Eksik görüşme", data.missingCoaches.length]);
  if (stats.messages !== undefined) metricItems.push(["Mesaj", stats.messages]);
  if (stats.feedback !== undefined) metricItems.push(["Geri bildirim", stats.feedback]);
  metrics.innerHTML = metricItems.map(([label, value]) => `<article class="metric-card"><b>${value}</b><span>${label}</span></article>`).join("");

  const appTable = document.querySelector("#applications-table");
  if (appTable && data.applications) {
    appTable.innerHTML = data.applications.map((item) => `
      <tr>
        <td>${item.type === "student" ? "Öğrenci" : "Koç"}</td>
        <td>${item.name}</td>
        <td>${item.city || "-"}</td>
        <td><span class="pill">${item.status}</span></td>
      </tr>
    `).join("");
  }

  const meetingsList = document.querySelector("#meetings-list");
  if (meetingsList && data.meetings) {
    meetingsList.innerHTML = data.meetings.map((item) => `
      <article class="record-item">
        <header><b>${item.student}</b><span class="pill">${item.status}</span></header>
        <span>${item.note}</span>
        <small>${item.coach} · ${formatDate(item.createdAt)}</small>
        ${item.status === "onay bekliyor" && data.user.role === "admin" ? `<button type="button" data-approve="${item.id}">Veli paneline aç</button>` : ""}
      </article>
    `).join("");
  }

  const messagesList = document.querySelector("#messages-list");
  if (messagesList && data.messages) {
    messagesList.innerHTML = data.messages.map((item) => `
      <article class="record-item">
        <header><b>${item.from} → ${item.to}</b></header>
        <span>${item.body}</span>
        <small>${formatDate(item.createdAt)}</small>
      </article>
    `).join("");
  }

  const logsList = document.querySelector("#logs-list");
  if (logsList && data.logs) {
    logsList.innerHTML = data.logs.map((item) => `
      <article class="record-item">
        <header><b>${item.action}</b><small>${formatDate(item.createdAt)}</small></header>
        <span>${item.detail}</span>
        <small>${item.actor}</small>
      </article>
    `).join("");
  }

  const usersList = document.querySelector("#users-list");
  if (usersList) {
    usersList.innerHTML = (data.users || []).map((item) => `
      <article class="record-item">
        <header><b>${item.name}</b><span class="pill">${item.role}</span></header>
        <span>${item.phone} · ${item.city || "-"}</span>
        ${data.user.role === "admin" ? `<button type="button" data-sms-credentials="${item.phone}">Giriş SMS'i</button>` : ""}
      </article>
    `).join("");
  }

  const assignmentsList = document.querySelector("#assignments-list");
  if (assignmentsList) {
    assignmentsList.innerHTML = (data.assignments || []).map((item) => `
      <article class="record-item">
        <header><b>${item.studentName}</b><span class="pill">Atandı</span></header>
        <span>Koç: ${item.coachName || "-"} · Koordinatör: ${item.coordinatorName || "-"}</span>
      </article>
    `).join("") || '<article class="record-item"><span>Henüz eşleştirme yok.</span></article>';
  }

  const weeklyNotesList = document.querySelector("#weekly-notes-list");
  if (weeklyNotesList) {
    weeklyNotesList.innerHTML = (data.weeklyNotes || []).map((item) => `
      <article class="record-item">
        <header><b>${item.studentName} · ${item.weekNumber}. hafta</b><span class="pill">${item.status}</span></header>
        <span>${item.parentNote || item.internalNote}</span>
        <small>${item.coachName} · performans ${item.performance || "-"}/5</small>
        ${data.user.role === "admin" && item.status !== "approved" ? `<button type="button" data-approve-weekly-note="${item.id}">Veliye aç</button>` : ""}
        ${data.user.role === "admin" ? `<button type="button" data-edit-weekly-note="${item.id}">Admin düzeltmesi</button>` : ""}
      </article>
    `).join("") || '<article class="record-item"><span>Henüz haftalık not yok.</span></article>';
  }

  const missingList = document.querySelector("#missing-coaches-list");
  if (missingList) {
    missingList.innerHTML = (data.missingCoaches || []).map((item) => `
      <article class="record-item">
        <header><b>${item.coachName}</b><span class="pill">${item.status}</span></header>
        <span>${item.studentName} için ${item.weekNumber}. hafta görüşü eksik.</span>
      </article>
    `).join("") || '<article class="record-item"><span>Bu hafta gecikmiş koç görünmüyor.</span></article>';
  }

  const feedbackList = document.querySelector("#feedback-list");
  if (feedbackList) {
    feedbackList.innerHTML = (data.feedback || []).map((item) => `
      <article class="record-item">
        <header><b>${item.subject}</b><span class="pill">${item.status}</span></header>
        <span>${item.messages?.[item.messages.length - 1]?.body || ""}</span>
        ${data.user.role === "admin" ? `<button type="button" data-reply-feedback="${item.id}">Cevapla</button><button type="button" data-close-feedback="${item.id}">Kapat</button>` : ""}
      </article>
    `).join("") || '<article class="record-item"><span>Geri bildirim yok.</span></article>';
  }

  const reportsList = document.querySelector("#reports-list");
  if (reportsList && data.reports) {
    const cityRows = Object.entries(data.reports.cityDistribution || {}).map(([city, count]) => `${city}: ${count}`).join(" · ");
    const coachRows = Object.entries(data.reports.coachPerformance || {}).map(([coach, count]) => `${coach}: ${count}`).join(" · ");
    reportsList.innerHTML = `
      <article class="record-item"><header><b>Aktif/Pasif</b></header><span>${data.reports.activeStudents || 0} aktif · ${data.reports.passiveStudents || 0} pasif öğrenci</span></article>
      <article class="record-item"><header><b>İl Dağılımı</b></header><span>${cityRows || "-"}</span></article>
      <article class="record-item"><header><b>Koç Performansı</b></header><span>${coachRows || "-"}</span></article>
      <article class="record-item"><header><b>Eksik Görüşme</b></header><span>${data.reports.missingMeetings || 0} kayıt</span></article>
    `;
  }

  const remoteTasks = document.querySelector("#remote-tasks");
  if (remoteTasks) {
    const taskPayload = data.remoteTasks;
    let taskData = null;
    if (taskPayload?.durum && typeof taskPayload.data === "string") {
      try {
        taskData = JSON.parse(taskPayload.data);
      } catch {
        taskData = null;
      }
    }
    if (!taskData?.ogrenci_gorevleri?.length) {
      remoteTasks.innerHTML = '<article class="record-item"><span>Gerçek KARE hesabıyla giriş yaptıysanız bugünkü görevler burada görünür.</span></article>';
    } else {
      remoteTasks.innerHTML = taskData.ogrenci_gorevleri.map((student) => `
        <article class="record-item task-student">
          <header>
            <b>${student.ogrenci_adi}</b>
            <span class="pill">${student.tamamlanan_gorev}/${student.toplam_gorev} tamamlandı</span>
          </header>
          <div class="task-list">
            ${student.gorevler.map((task) => `
              <label class="task-row">
                <input type="checkbox" data-remote-task="${task.gorev_takip_id}" ${task.tamamlandi ? "checked" : ""}>
                <span>${task.gorev_adi}</span>
                <small>${formatDate(task.tarih)}</small>
              </label>
            `).join("")}
          </div>
        </article>
      `).join("");
    }
  }
};

document.addEventListener("click", async (event) => {
  const approveButton = event.target.closest("[data-approve]");
  if (approveButton) {
    await fetch(apiUrl(`/api/meetings/${approveButton.dataset.approve}/approve`), { method: "PATCH" });
    await loadPanel();
  }

  if (event.target.closest("[data-logout]")) {
    await fetch(apiUrl("/api/logout"), { method: "POST" });
    window.location.href = BASE_PATH + "/login";
  }

  const smsButton = event.target.closest("[data-sms-credentials]");
  if (smsButton) {
    await fetch(apiUrl("/api/sms/credentials"), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ phone: smsButton.dataset.smsCredentials }),
    });
    await loadPanel();
  }

  const approveWeekly = event.target.closest("[data-approve-weekly-note]");
  if (approveWeekly) {
    await fetch(apiUrl(`/api/weekly-notes/${approveWeekly.dataset.approveWeeklyNote}/approve`), { method: "PATCH" });
    await loadPanel();
  }

  const editWeekly = event.target.closest("[data-edit-weekly-note]");
  if (editWeekly) {
    const parentNote = window.prompt("Veliye gösterilecek güncel not:");
    if (parentNote) {
      await fetch(apiUrl(`/api/weekly-notes/${editWeekly.dataset.editWeeklyNote}`), {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ parentNote }),
      });
      await loadPanel();
    }
  }

  const replyFeedback = event.target.closest("[data-reply-feedback]");
  if (replyFeedback) {
    const body = window.prompt("Cevap metni:");
    if (body) {
      await fetch(apiUrl(`/api/feedback/${replyFeedback.dataset.replyFeedback}/reply`), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ body }),
      });
      await loadPanel();
    }
  }

  const closeFeedback = event.target.closest("[data-close-feedback]");
  if (closeFeedback) {
    await fetch(apiUrl(`/api/feedback/${closeFeedback.dataset.closeFeedback}/close`), { method: "POST" });
    await loadPanel();
  }

  const remoteTask = event.target.closest("[data-remote-task]");
  if (remoteTask) {
    await fetch(apiUrl("/api/remote/tasks/update"), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        gorev_takip_id: Number(remoteTask.dataset.remoteTask),
        tamamlandi: remoteTask.checked,
      }),
    });
    await loadPanel();
  }
});

document.querySelector("[data-meeting-form]")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  await fetch(apiUrl("/api/meetings"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(serializeForm(form)),
  });
  form.reset();
  await loadPanel();
});

document.querySelector("[data-message-form]")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  await fetch(apiUrl("/api/messages"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(serializeForm(form)),
  });
  form.reset();
  await loadPanel();
});

document.querySelector("[data-user-form]")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  await fetch(apiUrl("/api/users"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(serializeForm(form)),
  });
  form.reset();
  await loadPanel();
});

document.querySelector("[data-assignment-form]")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  const payload = serializeForm(form);
  payload.studentPhones = payload.studentPhones.split(",").map((item) => item.trim()).filter(Boolean);
  await fetch(apiUrl("/api/assignments"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  form.reset();
  await loadPanel();
});

document.querySelector("[data-weekly-note-form]")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  const payload = serializeForm(form);
  payload.weekNumber = Number(payload.weekNumber);
  payload.performance = Number(payload.performance || 3);
  await fetch(apiUrl("/api/weekly-notes"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  form.reset();
  await loadPanel();
});

document.querySelector("[data-feedback-form]")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  await fetch(apiUrl("/api/feedback"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(serializeForm(form)),
  });
  form.reset();
  await loadPanel();
});

document.querySelector("[data-bulk-sms-form]")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  const payload = serializeForm(form);
  payload.phones = payload.phones.split(",").map((item) => item.trim()).filter(Boolean);
  await fetch(apiUrl("/api/sms/bulk"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  form.reset();
  await loadPanel();
});

loadPanel();
setupLocations();
