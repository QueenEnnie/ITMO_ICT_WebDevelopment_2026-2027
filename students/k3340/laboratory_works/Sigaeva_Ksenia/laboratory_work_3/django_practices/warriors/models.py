from django.db import models


class Profession(models.Model):
    title = models.CharField(max_length=120)
    description = models.TextField(blank=True)

    def __str__(self):
        return self.title


class Skill(models.Model):
    title = models.CharField(max_length=120, unique=True)

    def __str__(self):
        return self.title


class Warrior(models.Model):
    name = models.CharField(max_length=120)
    race = models.CharField(max_length=20)
    level = models.PositiveIntegerField(default=0)
    profession = models.ForeignKey(
        Profession, on_delete=models.SET_NULL, null=True, blank=True, related_name="warriors"
    )
    skills = models.ManyToManyField(Skill, through="WarriorSkill", related_name="warriors")

    def __str__(self):
        return self.name


class WarriorSkill(models.Model):
    warrior = models.ForeignKey(Warrior, on_delete=models.CASCADE, related_name="warrior_skills")
    skill = models.ForeignKey(Skill, on_delete=models.CASCADE, related_name="warrior_skills")
    level = models.PositiveIntegerField()

    class Meta:
        constraints = [models.UniqueConstraint(fields=["warrior", "skill"], name="unique_warrior_skill")]
