from django.core.management.base import BaseCommand

from warriors.models import Profession, Skill, Warrior, WarriorSkill


class Command(BaseCommand):
    help = "Создать данные для проверки API практики 3.2"

    def handle(self, *args, **options):
        developer, _ = Profession.objects.get_or_create(title="Разработчик", defaults={"description": "Создаёт программы"})
        analyst, _ = Profession.objects.get_or_create(title="Аналитик", defaults={"description": "Изучает данные"})
        python, _ = Skill.objects.get_or_create(title="Python")
        sql, _ = Skill.objects.get_or_create(title="SQL")
        warrior, _ = Warrior.objects.update_or_create(
            name="Николай", defaults={"race": "student", "level": 20, "profession": developer}
        )
        other, _ = Warrior.objects.update_or_create(
            name="Анна", defaults={"race": "developer", "level": 30, "profession": analyst}
        )
        WarriorSkill.objects.update_or_create(warrior=warrior, skill=python, defaults={"level": 15})
        WarriorSkill.objects.update_or_create(warrior=warrior, skill=sql, defaults={"level": 10})
        WarriorSkill.objects.update_or_create(warrior=other, skill=sql, defaults={"level": 25})
        self.stdout.write(f"Созданы воины {warrior.id} и {other.id}, профессии и навыки")
