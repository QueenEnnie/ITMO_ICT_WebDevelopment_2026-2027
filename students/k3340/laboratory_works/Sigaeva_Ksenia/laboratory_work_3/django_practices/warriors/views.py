from rest_framework import generics, status
from rest_framework.response import Response
from rest_framework.views import APIView

from .models import Skill, Warrior
from .serializers import (
    SkillSerializer,
    WarriorDetailSerializer,
    WarriorSerializer,
)


class SkillListCreateView(APIView):
    def get(self, request):
        return Response(SkillSerializer(Skill.objects.order_by("id"), many=True).data)

    def post(self, request):
        serializer = SkillSerializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        serializer.save()
        return Response(serializer.data, status=status.HTTP_201_CREATED)


class WarriorListView(generics.ListAPIView):
    queryset = (
        Warrior.objects.select_related("profession")
        .prefetch_related("warrior_skills__skill")
        .order_by("id")
    )
    serializer_class = WarriorDetailSerializer


class WarriorDetailView(generics.RetrieveUpdateDestroyAPIView):
    queryset = Warrior.objects.select_related("profession").prefetch_related("warrior_skills__skill")

    def get_serializer_class(self):
        if self.request.method in ("PUT", "PATCH"):
            return WarriorSerializer
        return WarriorDetailSerializer
