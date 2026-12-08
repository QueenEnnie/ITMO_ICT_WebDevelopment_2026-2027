from django.urls import path

from .views import SkillListCreateView, WarriorDetailView, WarriorListView

urlpatterns = [
    path("skills/", SkillListCreateView.as_view()),
    path("warriors/with-professions/", WarriorListView.as_view()),
    path("warriors/with-skills/", WarriorListView.as_view()),
    path("warriors/<int:pk>/", WarriorDetailView.as_view()),
]
