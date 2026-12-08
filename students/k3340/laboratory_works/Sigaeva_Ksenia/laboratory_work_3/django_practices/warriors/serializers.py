from rest_framework import serializers

from .models import Profession, Skill, Warrior, WarriorSkill


class SkillSerializer(serializers.ModelSerializer):
    class Meta:
        model = Skill
        fields = ["id", "title"]


class ProfessionSerializer(serializers.ModelSerializer):
    class Meta:
        model = Profession
        fields = ["id", "title", "description"]


class WarriorSkillSerializer(serializers.ModelSerializer):
    skill = SkillSerializer(read_only=True)

    class Meta:
        model = WarriorSkill
        fields = ["skill", "level"]


class WarriorSerializer(serializers.ModelSerializer):
    class Meta:
        model = Warrior
        fields = ["id", "name", "race", "level", "profession"]


class WarriorDetailSerializer(WarriorSerializer):
    profession = ProfessionSerializer(read_only=True)
    warrior_skills = WarriorSkillSerializer(many=True, read_only=True)

    class Meta(WarriorSerializer.Meta):
        fields = WarriorSerializer.Meta.fields + ["warrior_skills"]
